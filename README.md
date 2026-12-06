# HTTP from Scratch

A small Go project for learning how HTTP requests and responses work over TCP. It includes a basic HTTP/1.1 request parser, response writer, and server; it uses Go's `net` package rather than `net/http` for the server implementation.

## Requirements

- Go 1.26.5 (the version specified in `go.mod`)

## Run the HTTP server

From the repository root:

```sh
go run ./cmd/httpserver
```

The server listens on port `42069`. Press **Ctrl+C** to stop it.

Try the sample routes in another terminal:

```sh
curl -i http://localhost:42069/
curl -i http://localhost:42069/myproblem
curl -i http://localhost:42069/yourproblem
```

The default route returns `200 OK` with `All good, frfr`. `/myproblem` returns `400 Bad Request`, and `/yourproblem` returns `500 Internal Server Error`.

## TCP request inspector

The separate TCP listener reads and prints a parsed request:

```sh
go run ./cmd/tcplistener
```

It also listens on port `42069`, so stop the HTTP server before starting it. Send it a request with `curl http://localhost:42069/`.

## Test

Run all Go tests from the repository root:

```sh
go test ./...
```
