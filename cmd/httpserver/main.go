package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"http-from-scratch/internal/headers"
	"http-from-scratch/internal/request"
	"http-from-scratch/internal/response"
	"http-from-scratch/internal/server"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
)

const port = 42069

func response400() []byte {
	return []byte(`<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`)
}

func response500() []byte {
	return []byte(`<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`)
}

func respnse200() []byte {
	return []byte(`<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`)
}

func main() {
	server, err := server.Serve(port, func(w *response.Writer, req *request.Request) {
		h := response.GetDefaultHeaders(0)
		target := req.RequestLine.RequestTarget
		if strings.HasPrefix(target, "/httpbin") {
			path := strings.TrimPrefix(target, "/httpbin")
			res, err := http.Get("https://httpbin.org" + path)
			if err != nil {
				body := response500()
				h.Replace("Content-length", fmt.Sprintf("%d", len(body)))
				h.Replace("Content-type", "text/html")
				w.WriteStatusLine(response.StatusInternalServerError)
				w.WriteHeaders(h)
				w.WriteBody(body)
				return
			}
			defer res.Body.Close()
			h.Delete("Content-length")
			h.Set("Transfer-encoding", "chunked")
			h.Set("Trailer", "X-Content-SHA256, X-Content-Length")
			h.Replace("Content-type", "text/plain")

			w.WriteStatusLine(response.StatusOk)
			w.WriteHeaders(h)
			var fullbody []byte

			buf := make([]byte, 32)
			for {
				n, readErr := res.Body.Read(buf)
				if n > 0 {
					fullbody = append(fullbody, buf[:n]...)
					fmt.Printf("read %d bytes from upstream\n", n)
					if _, writeErr := w.WriteChunkedBody(buf[:n]); writeErr != nil {
						break
					}
				}
				if readErr == io.EOF {
					break
				}
				if readErr != nil {
					log.Printf("error reading upstream body: %v", readErr)
					break
				}
			}
			w.WriteChunkedBodyDone()
			sum := sha256.Sum256(fullbody)
			hasHex := hex.EncodeToString(sum[:])
			trailers := headers.NewHeaders()
			trailers.Set("X-Content-SHA256", hasHex)
			trailers.Set("X-Content-Length", strconv.Itoa(len(fullbody)))
			w.WriteTrailers(*trailers)
			return
		}
		if target == "/video" {
			data, err := os.ReadFile("assets/vim.mp4")
			if err != nil {
				errBody := response500()
				h.Replace("Content-length", strconv.Itoa(len(errBody)))
				h.Replace("Content-type", "text/html")
				w.WriteStatusLine(response.StatusInternalServerError)
				w.WriteHeaders(h)
				w.WriteBody(errBody)
			}
			h.Replace("Content-length", strconv.Itoa(len(data)))
			h.Replace("Content-type", "video/mp4")
			w.WriteStatusLine(response.StatusOk)
			w.WriteHeaders(h)
			w.WriteBody(data)
		}

		body := respnse200()
		status := response.StatusOk
		switch target {
		case "/yourproblem":
			body = response400()
			status = response.StatusBadRequest
		case "/myproblem":
			body = response500()
			status = response.StatusInternalServerError
		}
		h.Replace("Content-length", fmt.Sprintf("%d", len(body)))
		h.Replace("Content-type", "text/html")
		w.WriteStatusLine(status)
		w.WriteHeaders(h)
		w.WriteBody(body)
	})
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
