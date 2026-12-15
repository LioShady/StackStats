# StackStats

StackStats читает дамп Stack Overflow `Posts.xml` потоком, считает статистику по вопросам и размечает выборку из 20 000 вопросов локальной моделью. Полный файл в память не загружается, тексты вопросов в базе не хранятся.

Дамп ожидается по пути `E:/stackoverflow.com/Posts.xml`. В `docker-compose.yml` он монтируется в контейнер ingest только на чтение.

## Сервисы

| Сервис | Роль | Порт на хосте |
|---|---|---|
| ingest | Поток по XML, агрегаты и выборка | — |
| stats | MongoDB и gRPC-агрегаты. Каталог в репозитории: `backend/services/data` | 50052 |
| gateway | HTTP API для дашборда | 8088 |
| frontend | Дашборд | 5173 |
| mongo | MongoDB 7, replica set `rs0` | 27017 |
| rabbitmq | Очередь выборки `semantic.samples`. Профиль `semantic` | 5672 |
| enricher | Метки модели. Профиль `semantic`; для GPU запускается на хосте | — |
| ollama | Модель в Compose. Профиль `semantic`, без видеокарты | 11434 |

Ingest и gateway ходят в stats по gRPC. В очередь попадает только семантическая выборка. Kafka не используется.

Ingest — одноразовый контейнер. Код выхода 0 значит, что файл дочитан. `mongo-init` тоже завершается с кодом 0: он один раз инициализирует replica set.

## Что хранится

Отдельной коллекции вопросов нет. Из строки с `PostTypeId="1"` берутся год, автор, признак принятого ответа и теги.

- `tag_years` — пара «тег + год». Поле `questions` увеличивается на 1 за каждый тег. Вопрос с тремя тегами даёт три учёта, поэтому сумма по базе больше числа вопросов в XML.
- `author_years`, `author_counts` — разные авторы вопросов в каждом году. Один автор с несколькими вопросами за год считается один раз. Ответы и записи без `OwnerUserId` не входят.
- `checkpoints` — байтовое смещение, до которого файл уже обработан.
- `ingest_batches` — метки уже применённых кусков, чтобы повторный запуск не посчитал их снова.
- `semantic_sample`, `semantic_sample_items`, `semantic_labels` — выборка и метки модели.

**Question authors** на дашборде — число разных авторов, задавших хотя бы один вопрос в этом году.

## Дашборд

После запуска: [http://localhost:5173](http://localhost:5173). API: [http://localhost:8088/healthz](http://localhost:8088/healthz).

Графики: Question authors, Technology popularity, Resolved questions, Inferred topics, Question intent, Wording, Errors and answers.

Таблицы: Tag catalog, Tags by year, Year ledger, Resolved by year. В таблицах по тегам вопрос с несколькими тегами учитывается в каждом теге.

## Запуск статистики

Из корня репозитория:

```powershell
docker compose up -d --build
```

Профиль `semantic` при этом не стартует. Дашборд по тегам и авторам работает без модели.

Остановка без удаления данных:

```powershell
docker compose stop
```

Том `mongo-data` сохраняет агрегаты. `docker compose down -v` его удаляет.

## Семантическая выборка

Выборка — 20 000 вопросов с наименьшим хешем `FNV-64a` от `Id`. Это не первые и не самые популярные вопросы. Повторный проход даёт тот же набор.

В выборку не попадают ответы, вопросы без года, без тегов и с текстом короче 40 символов. В модель уходят заголовок и текст без HTML, обрезанные до 1 500 символов, и первый тег. Год и принятый ответ берутся из XML.

Пока набор не полон, в него входит каждый подходящий вопрос. Дальше новая строка сравнивается с худшим участником набора: худший хеш отбрасывается сразу, лучший заменяет худшего. В памяти лежат только текущие 20 000 записей.

Модель за один вызов возвращает JSON:

- `topic` — короткое название темы;
- `intent` — `bug`, `how-to`, `comparison`, `concept` или `design`;
- `tone` — `neutral`, `frustrated`, `confused` или `urgent`;
- `has_error` — есть ли в вопросе конкретная ошибка.

Уже размеченные `Id` в очередь повторно не отправляются.

Для видеокарты Ollama запускается на хосте, не сервисом Compose. Модель по умолчанию — `llama3.2`.

```powershell
ollama pull llama3.2
docker compose --profile semantic up -d rabbitmq
$env:RABBIT_URL = "amqp://guest:guest@rabbitmq:5672/"
$env:SAMPLE_SIZE = "20000"
docker compose up -d --no-deps --force-recreate ingest
```

Когда ingest дочитает файл, в логе будет `sample published`. Обогатитель на хосте, из каталога `backend`:

```powershell
$env:RABBIT_URL = "amqp://guest:guest@localhost:5672/"
$env:STATS_GRPC_ADDR = "localhost:50052"
go run ./services/enricher/src
```

Пустой `RABBIT_URL` у ingest сохраняет выборку, но не публикует её. Переменная читается при создании контейнера.

## Счётчик вопросов в XML

Число уникальных вопросов в базе не хранится. Его можно посчитать по файлу из каталога `backend`:

```powershell
go run ./services/ingest/cmd/countquestions -file "E:\stackoverflow.com\Posts.xml"
```

Скрипт считает строки с `PostTypeId="1"` и проверяет, что `Id` не повторяется.

## Разработка

Go 1.26, модуль `StackStats` в `backend/`. Контракты — `backend/proto`, код генерируется из `backend`:

```powershell
buf generate
```

Проверки:

```powershell
cd backend
go test ./...
cd ../frontend
npx tsc -b
```
