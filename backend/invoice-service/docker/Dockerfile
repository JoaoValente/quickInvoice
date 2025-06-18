FROM golang:1.24.3-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o invoice-service ./api/cmd/main.go

FROM alpine
WORKDIR /app
COPY --from=build /app/invoice-service .
EXPOSE 8081
CMD ["./invoice-service"]