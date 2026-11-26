# URLShortener

A simple URL shortener built with Go, Gin, and PostgreSQL. Turn long URLs into short links, track how many times they're clicked, and let them expire automatically.

## Features

- Shorten any URL into a short code
- Redirect from the short code to the original URL
- Click count tracking
- Link expiry

## Tech Stack

- [Go](https://go.dev/)
- [Gin](https://github.com/gin-gonic/gin)
- [PostgreSQL](https://www.postgresql.org/)

## Getting Started

### Prerequisites

- Go installed
- A running PostgreSQL database

### Installation

1. Clone the repository:

   ```bash
   git clone <your-repo-url>
   cd URLShortener
   ```

2. Install dependencies:

   ```bash
   go mod download
   ```

3. Configure your PostgreSQL connection (database host, user, password, and name) in the project's configuration.

4. Run the app:

   ```bash
   go run main.go
   ```

## API Endpoints

| Method | Endpoint  | Description                          |
| ------ | --------- | ------------------------------------ |
| POST   | `/shorten` | Create a short URL from a long URL  |
| GET    | `/:code`  | Redirect to the original URL         |

### Shorten a URL

```http
POST /shorten
Content-Type: application/json

{
  "url": "https://example.com/some/very/long/path"
}
```

### Use a short URL

```http
GET /:code
```

Visiting a short link redirects you to the original URL and increases its click count. Expired links are no longer redirected.
