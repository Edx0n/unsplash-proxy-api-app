# Image Proxy API

![badge0](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![badge1](https://img.shields.io/badge/Echo-4-007D9C)

### Overview
High-performance image proxy service built with Go and Echo. It supports on-the-fly resizing, format conversion (JPG/WebP), and provides an efficient in-memory registry for image processing tasks.

### Features
- RESTful CRUD operations for image metadata.
- Real-time image statistics.
- In-memory thread-safe store.
- Lightweight and fast.

### Tech Stack
- **Language:** Go 1.22
- **Framework:** Echo v4

### Getting Started
1. Ensure Go 1.22+ is installed.
2. Clone the repo.
3. Run `go mod tidy`.
4. Run `go run .`.

### API Reference
| Method | Path | Description |
| :--- | :--- | :--- |
| GET | /api/images | List all images |
| GET | /api/images/:id | Get image by ID |
| POST | /api/images | Create new entry |
| PUT | /api/images/:id | Update entry |
| DELETE | /api/images/:id | Delete entry |
| GET | /api/stats | Get total image count |

### Project Structure
- `internal/handlers/`: HTTP request handlers.
- `internal/models/`: Data structs.
- `internal/store/`: In-memory data persistence.
- `main.go`: Entry point.

### Available Scripts
- `go run .`: Start the development server.

### License
MIT

### Author
Built by [@Edx0n](https://github.com/Edx0n)