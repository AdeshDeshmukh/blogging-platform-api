# Blogging Platform API

A RESTful API for a personal blogging platform built with Go.

## Features

- Create, Read, Update, Delete blog posts
- Search posts by term (searches title, content, category)
- JSON API with proper HTTP status codes

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/posts` | Get all posts |
| GET | `/posts?term=X` | Search posts |
| GET | `/posts/{id}` | Get single post |
| POST | `/posts` | Create new post |
| PUT | `/posts/{id}` | Update post |
| DELETE | `/posts/{id}` | Delete post |

## Run

```bash
go run main.go
```

Server starts at `http://localhost:8080`

## Example Usage

```bash
# Create post
curl -X POST http://localhost:8080/posts \
  -H "Content-Type: application/json" \
  -d '{"title":"Hello","content":"World","category":"Tech","tags":["go"]}'

# Get all posts
curl http://localhost:8080/posts

# Search posts
curl "http://localhost:8080/posts?term=tech"

# Update post
curl -X PUT http://localhost:8080/posts/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Updated","content":"New content","category":"Tech","tags":["go"]}'

# Delete post
curl -X DELETE http://localhost:8080/posts/1
```

## Project Structure

```
.
├── main.go              # Entry point
├── handlers/posts.go    # HTTP handlers
├── models/post.go       # Data models
├── repository/
│   ├── repository.go    # Interface
│   └── memory.go        # In-memory implementation
└── middleware/logging.go # Request logging
```
