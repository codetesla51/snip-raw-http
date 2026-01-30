# Snip - URL Shortener

A fast and lightweight URL shortener built with **raw HTTP** in Go — no frameworks, just pure TCP socket handling.

## 🚀 Live Demo

**[https://raw-http-codetesla517280-54ciyk8p.leapcell.dev/](https://raw-http-codetesla517280-54ciyk8p.leapcell.dev/)**

## ✨ Features

- **Raw HTTP Implementation** - Built using [raw-http](https://github.com/codetesla51/raw-http), a custom HTTP server that handles requests at the TCP level
- **URL Shortening** - Generate short, shareable links
- **Click Tracking** - Track how many times each link is accessed
- **Recent URLs** - View recently created short links
- **Statistics** - Get insights on URL usage

## 🛠️ Tech Stack

- **Go** - Backend language
- **Raw HTTP** - Custom HTTP server (no net/http)
- **PostgreSQL** - Database for storing URLs

## 📡 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | Home page |
| POST | `/api/shorten` | Create a short URL |
| GET | `/api/info/:code` | Get URL information |
| GET | `/api/stats` | Get overall statistics |
| GET | `/api/recent` | Get recent URLs |
| GET | `/:code` | Redirect to original URL |

## 🏃 Running Locally

1. Clone the repository:
   ```bash
   git clone https://github.com/codetesla51/raw-http.git
   cd raw-http
   ```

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

## 📦 Project Structure

```
├── main.go          # Application entry point
├── config/          # Configuration management
├── database/        # Database connection & migrations
├── handlers/        # HTTP request handlers
├── models/          # Data models
└── pages/           # HTML templates
```

## 🔗 Related

- [raw-http](https://github.com/codetesla51/raw-http) - The raw HTTP server library powering this project

## 📄 License

MIT License
