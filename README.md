# Go URL Shortener API

A fast, lightweight, and professional RESTful API for URL shortening, built with Go (Golang). 

This project demonstrates clean architecture, standard library `net/http` compatibility via `chi` router, and efficient data persistence using SQLite. Designed as a showcase of best practices in building backend services with Go.

## 🚀 Features

- **Shorten URLs**: Convert long URLs into compact, shareable short links.
- **Fast Redirects**: Quickly redirect users from short links to original destinations.
- **Click Analytics**: Track the number of times a short link is clicked.
- **Clean Architecture**: Separation of concerns using Handler, Service, and Repository layers.
- **Dependency Injection**: Loose coupling for easier testing and maintainability.
- **Concurrency**: Asynchronous click tracking to prevent redirect latency.

## 🛠️ Tech Stack

- **Language:** Go (1.20+)
- **Router:** [go-chi/chi](https://github.com/go-chi/chi) (Lightweight, idiomatic router)
- **Database:** SQLite3 via [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3)
- **Environment Management:** [joho/godotenv](https://github.com/joho/godotenv)

## 📁 Project Structure

```text
├── cmd/
│   └── api/
│       └── main.go           # Application entry point
├── database/
│   └── db.go                 # Database connection & auto-migration
├── internal/
│   ├── config/               # Environment variables configuration
│   ├── handler/              # HTTP Handlers (Controllers)
│   ├── model/                # Data structures and JSON shapes
│   ├── repository/           # Database interaction layer
│   └── service/              # Core business logic
├── .env.example              # Sample environment variables
├── go.mod                    # Go module dependencies
└── README.md
```

## ⚙️ Getting Started

### Prerequisites

- [Go](https://golang.org/doc/install) installed on your machine
- GCC (C compiler) installed (required by `go-sqlite3` driver)

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/yourusername/url-shortener.git
   cd url-shortener
   ```

2. Setup environment variables:
   ```bash
   cp .env.example .env
   # Edit .env if you wish to change the default port or DB path
   ```

3. Download dependencies:
   ```bash
   go mod download
   ```

4. Run the application:
   ```bash
   go run cmd/api/main.go
   ```

The server will start on `http://localhost:8080`. The SQLite database will be automatically created and migrated on the first run.

## 📖 API Documentation

### 1. Shorten a URL
- **Endpoint:** `POST /api/shorten`
- **Body:**
  ```json
  {
    "url": "https://www.example.com/very-long-url-path"
  }
  ```
- **Response (201 Created):**
  ```json
  {
    "short_url": "http://localhost:8080/A1b2C3",
    "original_url": "https://www.example.com/very-long-url-path"
  }
  ```

### 2. Redirect to Original URL
- **Endpoint:** `GET /{short_code}`
- **Response:** `301 Moved Permanently` (Redirects to original URL)

### 3. Get URL Stats
- **Endpoint:** `GET /api/stats/{short_code}`
- **Response (200 OK):**
  ```json
  {
    "id": 1,
    "short_code": "A1b2C3",
    "original_url": "https://www.example.com/very-long-url-path",
    "clicks": 42,
    "created_at": "2023-10-25T14:48:00Z"
  }
  ```

## 🤝 Contributing

Contributions, issues, and feature requests are welcome!

## 📝 License

This project is licensed under the MIT License.
