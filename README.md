# Go Project Boilerplate

This is a boilerplate for a Go web application that demonstrates a clean architecture with separate layers for models, services, controllers, and routes.

## Project Structure

```
go-project-boilerplate
├── cmd
│   └── main.go          # Entry point of the application
├── controllers
│   └── controller.go    # HTTP request handlers
├── models
│   └── model.go         # Data structures
├── routes
│   └── routes.go        # Route definitions
├── services
│   └── service.go       # Business logic
├── go.mod               # Module definition and dependencies
└── README.md            # Project documentation
```

## Setup Instructions

1. **Clone the repository:**
   ```
   git clone <repository-url>
   cd go-project-boilerplate
   ```

2. **Install dependencies:**
   ```
   go mod tidy
   ```

3. **Run the application:**
   ```
   go run cmd/main.go
   ```

## Usage Examples

- **Get Items:**
  - Endpoint: `GET /items`
  - Description: Retrieves a list of items.

- **Create Item:**
  - Endpoint: `POST /items`
  - Description: Creates a new item. Requires a JSON body with `name` and `price` fields.

## Contributing

Feel free to submit issues or pull requests for improvements or bug fixes.