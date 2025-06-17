FROM golang:1.21-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o nif-service main.go

FROM alpine
WORKDIR /app
COPY --from=build /app/nif-service .
EXPOSE 8084
CMD ["./nif-service"]