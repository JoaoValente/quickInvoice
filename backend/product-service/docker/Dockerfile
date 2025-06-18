FROM golang:1.24.3-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o product-service ./api/cmd/main.go

FROM alpine
WORKDIR /app
COPY --from=build /app/product-service .
EXPOSE 8082
CMD ["./product-service"]