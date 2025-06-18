FROM golang:1.24.3-alpine AS build
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o user-service ./api/cmd/main.go

FROM alpine
WORKDIR /app
COPY --from=build /app/user-service .
EXPOSE 8083
CMD ["./user-service"]