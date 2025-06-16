# Invoices Microservices Project

A modern microservices-based application for managing invoices, featuring:

- **Go Backend API** (manual entry, invoice management, RabbitMQ integration)
- **Flask AI Microservice** (HEIC image OCR & QR code extraction)
- **Angular Frontend** (manual entry, upload, gallery)
- **MongoDB** (data storage)
- **RabbitMQ** (message queue for async/event-driven tasks)
- **Docker Compose** (easy orchestration of all services)

---

## 📦 Project Structure

```
invoices/
│
├── backend/             # Go API microservice
│   ├── api/
│   │   ├── controllers/
│   │   ├── models/
│   │   ├── routes/
│   │   └── services/
│   ├── go.mod
│   ├── Dockerfile
│   └── ...
│
├── ai-microservice/     # Flask microservice for OCR/QR
│   ├── app.py
│   ├── requirements.txt
│   ├── Dockerfile
│   └── ...
│
├── frontend/            # Angular frontend
│   ├── src/
│   ├── Dockerfile
│   └── ...
│
├── docker-compose.yml   # Orchestrates all services
└── README.md
```

---

## 🚀 Quick Start

### 1. **Clone the repository**
```sh
git clone <repository-url>
cd invoices
```

### 2. **Set up environment variables**
Create a `.env` file in `backend/` with:
```
MONGO_USER=your_mongo_user
MONGO_PASS=your_mongo_pass
```

### 3. **Build and run all services**
```sh
docker compose up --build
```

- Go backend: [http://localhost:8080](http://localhost:8080)
- Angular frontend: [http://localhost:4200](http://localhost:4200)
- Flask AI microservice: [http://localhost:5000](http://localhost:5000)
- RabbitMQ Management: [http://localhost:15672](http://localhost:15672) (user: guest, pass: guest)
- MongoDB: [localhost:27017](localhost:27017)

---

## 🧩 Microservices Overview

### **Backend (Go)**
- REST API for invoices and products
- Manual entry, upload, fetch, update, delete invoices
- Publishes/consumes events via RabbitMQ
- Connects to MongoDB

### **AI Microservice (Flask)**
- Accepts `.HEIC` invoice images
- Extracts text (OCR) and QR codes
- Returns results as JSON

### **Frontend (Angular)**
- Manual invoice entry form
- Invoice upload with drag & drop
- Invoice gallery

---

## 📝 Example API Endpoints

- `POST /api/products` — Add a product
- `POST /api/invoices/upload` — Upload an invoice (.HEIC)
- `GET /api/invoices` — Fetch all invoices
- `POST /api/invoices` — Add a new invoice (manual)
- `GET /api/invoices/:id` — Fetch invoice by ID
- `DELETE /api/invoices/:id` — Delete invoice by ID

---

## 🛠️ Development

- **Backend:** Go 1.24+, Gin, MongoDB driver, RabbitMQ
- **AI Microservice:** Python 3.11+, Flask, Pillow, pyheif, pytesseract, OpenCV, pyzbar
- **Frontend:** Angular 17+, Bootstrap, TailwindCSS

---

## 🐳 Docker Compose Services

- **backend**: Go API
- **ai-microservice**: Flask OCR/QR
- **frontend**: Angular app
- **mongo**: MongoDB database
- **rabbitmq**: Message broker

---

## 📄 License

MIT

---

## 🤝 Contributing

Pull requests and issues are welcome!