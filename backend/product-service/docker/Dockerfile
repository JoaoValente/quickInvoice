FROM golang:1.21-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o product-service main.go

FROM alpine
WORKDIR /app
COPY --from=build /app/product-service .
EXPOSE 8082
CMD ["./product-service"]