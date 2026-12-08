# Addis Eats API

## About the Project

Addis Eats API is a simple food ordering REST API built using Go. It allows users to view available food items, place orders, check their orders, and cancel them.

I built this project to practice working with Go, handling HTTP requests, and organizing code into different packages.

## Features

- View all available dishes.
- View a dish by its ID.
- Place a food order.
- Automatically calculate order costs and delivery fees.
- View all orders.
- Cancel an order.
- Handle invalid requests and errors.

## Technologies Used

- Go 1.24.4
- REST API
- JSON
- Go standard library

## Project Structure

```text
addis-eats-api/
├── cmd/
│   └── api/
├── docs/       # Generated Swagger documentation
├── internal/
│   ├── delivery/
│   ├── menu/
│   ├── order/
│   └── validator/
├── go.mod
└── README.md
```

## How to Run

Make sure Go is installed, then open the project folder in your terminal.

Run the following command to start the server:

```bash
go run ./cmd/api
```

The API will run at:

```text
http://localhost:8080
```

The API allows browser requests from `http://localhost:3000` by default. Set
`CORS_ORIGINS` to a comma-separated list to allow other origins, for example:

```powershell
$env:CORS_ORIGINS = "http://localhost:3000,https://example.com"
go run ./cmd/api
```

Responses include an `X-Request-Id` header. You can provide this header on a
request to use your own correlation ID; requests are logged with their ID,
method, path, status, and duration.

Set `ENV=production` to emit JSON structured logs; development mode uses
human-readable text logs. Swagger UI is available at
`http://localhost:8080/swagger/index.html`.

Requests are limited to 2 per second per client IP, with a burst allowance of
4. Login allows 5 attempts per minute per client IP. Throttled responses return
HTTP 429 and a `Retry-After` header.

## Docker

Build the image from the project directory:

```bash
docker build -t addis-eats-api .
```

Run it in development mode:

```bash
docker run --rm -p 8080:8080 addis-eats-api
```

For production, provide a strong `JWT_SECRET` and `ENV=production`. The current
in-memory user store has no production accounts; configure a persistent user
store before deploying for real users.

## Authentication

Order endpoints require a bearer access token. Use `POST /v1/auth/login` with a
phone number and password to receive access and refresh tokens. Refresh tokens
are single-use and can be rotated with `POST /v1/auth/refresh`.

The in-memory development users are `0911223344` / `Customer123!`,
`0922334455` / `Courier123!`, and `0933445566` / `Restaurant123!`. These are
sample credentials only. Set a strong `JWT_SECRET` before running with
`ENV=production`; the server refuses to start in other environments without a
32-character secret. Demo accounts are disabled outside development; connect a
persistent user store to provision production accounts.

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Check if the server is running |
| GET | `/swagger/` | Open interactive API documentation |
| GET | `/menu` | View all dishes |
| GET | `/menu/{id}` | View one dish |
| POST | `/orders` | Create an order |
| GET | `/orders` | View orders allowed for your role |
| DELETE | `/orders/{id}` | Cancel an order |
| POST | `/v1/auth/login` | Sign in and receive tokens |
| POST | `/v1/auth/refresh` | Rotate a refresh token |

The versioned API aliases are also available: `GET /v1/health`, `GET /v1/dishes`,
`GET /v1/dishes/{id}`, `GET /v1/orders`, `POST /v1/orders`,
`GET /v1/orders/{id}`, and `PATCH /v1/orders/{id}`. Existing routes remain supported.

### Menu pagination and filtering

`GET /menu` (or `GET /v1/dishes`) accepts `page`, `limit`, `fasting`, and `sort`
query parameters. For example, `/v1/dishes?page=1&limit=5&fasting=true&sort=-price`
returns a page of fasting dishes sorted by price, highest first. Limits are capped
at 100. The response includes pagination metadata, and the menu supports ETags and
`If-None-Match` conditional requests.

### Order validation and status

Order creation validates the delivery area, TeleBirr mobile number, dish IDs,
duplicate dishes, and a maximum of 50 dishes. Ethiopian numbers using the `+251`
prefix and spaces or hyphens are normalized to the local `09...` or `07...` format.
Invalid fields return HTTP 422 with a field-error map.

Orders start with status `placed`. Update them one step at a time with
`PATCH /v1/orders/{id}` and a JSON body such as `{"status":"accepted"}`. The
supported progression is `placed` -> `accepted` -> `cooking` -> `on_the_way` ->
`delivered`; skipped or backward transitions return HTTP 409.

## Running Tests

To run the project tests, use:

```bash
go test ./...
```

## Note

Orders are stored in memory, so they will be cleared when the server is restarted.