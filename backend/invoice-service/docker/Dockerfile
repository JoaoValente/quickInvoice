FROM golang:1.21-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o invoice-service main.go

FROM alpine
WORKDIR /app
COPY --from=build /app/invoice-service .
EXPOSE 8081
CMD ["./invoice-service"]