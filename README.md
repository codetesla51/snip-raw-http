# Snip - URL Shortener

A simple URL shortener built with raw HTTP in Go — no frameworks, just pure TCP socket handling.

Built using [raw-http](https://github.com/codetesla51/raw-http), a lightweight HTTP server library that handles requests at the TCP level without relying on Go's `net/http` package.

## Live Demo

**[https://snip-raw-http-codetesla517280-jpuhwx76.leapcell.dev/](https://snip-raw-http-codetesla517280-jpuhwx76.leapcell.dev/)**

## Features

- URL shortening with custom short codes
- Click tracking for each shortened link
- View recently created short links
- Statistics on URL usage
wtd
## Tech Stack

- **Go** - Backend language
- **[raw-http](https://github.com/codetesla51/raw-http)** - Custom HTTP server library
- **PostgreSQL** - Database

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | Home page |
| POST | `/api/shorten` | Create a short URL |
| GET | `/api/info/:code` | Get URL information |
| GET | `/api/stats` | Get overall statistics |
| GET | `/api/recent` | Get recent URLs |
| GET | `/:code` | Redirect to original URL |

## Running Locally

1. Clone the repository

2. Set up environment variables:
   ```bash
   # Create .env file with:
   DB_HOST=your_db_host
   DB_PORT=5432
   DB_USER=your_user
   DB_PASSWORD=your_password
   DB_NAME=your_database
   SERVER_PORT=:8080
   ```

3. Run the application:
   ```bash
   go run main.go
   ```

## Project Structure

```
├── main.go          # Application entry point
├── config/          # Configuration management
├── database/        # Database connection & migrations
├── handlers/        # HTTP request handlers
├── models/          # Data models
└── pages/           # HTML templates
```

## License

MIT License
