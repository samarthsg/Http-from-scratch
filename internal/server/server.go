package server

import (
	"fmt"
	"http-from-scratch/internal/request"
	"http-from-scratch/internal/response"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	Listener net.Listener
	Closed   atomic.Bool
	handler  Handler
}

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

type Handler func(w *response.Writer, req *request.Request)

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	server := &Server{
		Listener: listener,
		handler:  handler,
	}
	go server.listen()
	return server, nil
}

func (s *Server) Close() error {
	s.Closed.Store(true)
	return s.Listener.Close()
}

func (s *Server) listen() {
	for {
		conn, err := s.Listener.Accept()
		if err != nil {
			if s.Closed.Load() {
				return
			}
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	responseWriter := response.NewWriter(conn)

	req, err := request.RequestFromReader(conn)
	if err != nil {
		responseWriter.WriteStatusLine(response.StatusBadRequest)
		responseWriter.WriteHeaders(response.GetDefaultHeaders(0))
		return
	}
	s.handler(responseWriter, req)
}

/*fmt.Println("Request line:")
fmt.Println("- Method:", req.RequestLine.Method)
fmt.Println("- Target:", req.RequestLine.RequestTarget)
fmt.Println("- HTTP version:", req.RequestLine.HttpVersion)
fmt.Println("Headers")
req.Headers.ForEach(func(key, value string) {
	fmt.Printf("%s: %s\n", key, value)
})
fmt.Println("Body:")
fmt.Println("BODY_STRING")
fmt.Println(string(req.Body))
*/
