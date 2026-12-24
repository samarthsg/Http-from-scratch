# HTTP from Scratch

A small Go HTTP/1.1 server built from scratch for learning how requests and responses work over TCP.

The project implements:

- HTTP/1.1 request parsing, including request lines, headers, and bodies
- Case-insensitive header parsing and lookup
- HTTP response writing with status lines, headers, and bodies
- Chunked transfer encoding and response trailers
- A custom TCP server using Go's `net` package
- Concurrent client connection handling
- Graceful shutdown on `SIGINT` or `SIGTERM`
- `/httpbin/*` proxying to httpbin.org

## Requirements

- Go 1.26.5 or the version specified in `go.mod`

## Run

From the repository root:

```sh
go run ./cmd/httpserver
```

The server listens on port `42069`. Press **Ctrl+C** to stop it.

## Routes

| Route | Status | Response |
| --- | --- | --- |
| `/` | `200 OK` | HTML success page |
| `/yourproblem` | `400 Bad Request` | HTML bad-request page |
| `/myproblem` | `500 Internal Server Error` | HTML server-error page |
| `/httpbin/*` | Upstream status | Proxied httpbin response with chunked encoding |
| `/video` | `200 OK` | MP4 video from `assets/vim.mp4` |

Examples:

```sh
curl -i http://localhost:42069/
curl -i http://localhost:42069/yourproblem
curl -i http://localhost:42069/myproblem
curl -i http://localhost:42069/httpbin/html
curl -i http://localhost:42069/video --output video.mp4
```

## Test

Run all Go tests from the repository root:

```sh
go test ./...
```
