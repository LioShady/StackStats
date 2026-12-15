FROM golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/stats ./services/data/src

FROM alpine:3.22
WORKDIR /app
COPY --from=build /out/stats /usr/local/bin/stats
EXPOSE 50052
ENTRYPOINT ["stats"]
