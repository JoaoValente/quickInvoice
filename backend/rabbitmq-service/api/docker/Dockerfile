FROM golang:1.24.3-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o rabbitmq-service ./api/cmd/main.go

FROM alpine
WORKDIR /app
COPY --from=build /app/rabbitmq-service .
EXPOSE 5672
CMD ["./rabbitmq-service"]