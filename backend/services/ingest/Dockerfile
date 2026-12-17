FROM golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/ingest ./services/ingest/src

FROM alpine:3.22
WORKDIR /app
COPY --from=build /out/ingest /usr/local/bin/ingest
ENTRYPOINT ["ingest"]
