package server

import (
	"bytes"
	"fmt"
	"http-from-scratch/internal/request"
	"http-from-scratch/internal/response"
	"io"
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

type Handler func(w io.Writer, req *request.Request) *HandlerError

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
	headers := response.GetDefaultHeaders(0)
	req, err := request.RequestFromReader(conn)
	if err != nil {
		response.WriteStatusLine(conn, response.StatusBadRequest)
		response.WriteHeaders(conn, headers)
		return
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
	writer := bytes.NewBuffer([]byte{})
	handlerError := s.handler(writer, req)
	var body []byte = nil
	var status response.StatusCode = response.StatusOk
	if handlerError != nil {
		status = handlerError.StatusCode
		body = []byte(handlerError.Message)
	} else {
		body = writer.Bytes()
	}
	headers.Replace("Content-length", fmt.Sprintf("%d", len(body)))
	response.WriteStatusLine(conn, status)
	response.WriteHeaders(conn, headers)
	conn.Write(body)
}
