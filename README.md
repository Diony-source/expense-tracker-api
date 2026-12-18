# Expense Tracker REST API

A lightweight RESTful Expense Tracker API built from scratch using only the Go standard library (`net/http`, `encoding/json`, `os`) with zero external dependencies and local JSON file persistence.

## Features

- Full REST routing using Go 1.22+ `http.NewServeMux()` with method matching and path parameters (`r.PathValue`)
- Create, list, and delete expenses persisted locally in `expenses.json`
- Category spending summary with optional case-insensitive `?category=` query filtering
- Input validation, whitespace trimming, and lowercase category normalization
- Consistent JSON responses and structured JSON error handling (`{"error": "..."}`) with proper HTTP status codes (`200`, `201`, `204`, `400`, `404`, `500`)
- Clean separation of concerns across `models.go`, `storage.go`, `handlers.go`, and `main.go`

## Project Structure

```text
expense-tracker-api/
├── main.go       # HTTP server startup and ServeMux route registration
├── models.go     # Expense data model and JSON struct tags
├── storage.go    # JSON file load/save persistence logic
├── handlers.go   # HTTP handlers and JSON response/error helpers
└── go.mod
```

## Getting Started

**Requirements:** Go 1.22 or higher

```bash
git clone https://github.com/Diony-source/expense-tracker-api.git
cd expense-tracker-api
go run .
```

The server starts on `http://localhost:8080`.

## API Endpoints

| Method | Endpoint | Description | Status Codes |
| :--- | :--- | :--- | :--- |
| `GET` | `/ping` | Health check (`Pong!`) | `200` |
| `GET` | `/expenses` | List all expenses | `200`, `500` |
| `POST` | `/expenses` | Create a new expense | `201`, `400`, `500` |
| `DELETE` | `/expenses/{id}` | Delete an expense by ID | `204`, `400`, `404`, `500` |
| `GET` | `/expenses/summary` | Total spending grouped by category (supports `?category=<name>`) | `200`, `500` |

## Example Requests

**Create an expense:**
```bash
curl -i -X POST http://localhost:8080/expenses \
  -H "Content-Type: application/json" \
  -d '{"description": "Filter Coffee", "category": "Food", "amount": 120.5}'
```

**Get category summary (optional filter):**
```bash
curl -i "http://localhost:8080/expenses/summary?category=food"
```

**Delete an expense:**
```bash
curl -i -X DELETE http://localhost:8080/expenses/1
```