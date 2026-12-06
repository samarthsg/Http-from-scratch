package response

import (
	"fmt"
	"http-from-scratch/internal/headers"
	"io"
	"strconv"
)

type StatusCode int

const (
	StatusOk                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	var reason string
	switch statusCode {
	case StatusOk:
		reason = "OK"
	case StatusBadRequest:
		reason = "Bad Request"
	case StatusInternalServerError:
		reason = "Internal Server Error"
	}
	var line string
	if reason != "" {
		line = fmt.Sprintf("HTTP/1.1 %d %s\r\n", statusCode, reason)
	} else {
		line = fmt.Sprintf("HTTP/1.1 %d \r\n", statusCode)
	}
	_, err := w.Write([]byte(line))
	if err != nil {
		return err
	}
	return nil
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	b := []byte{}
	headers.ForEach(func(key, value string) {
		b = fmt.Appendf(b, "%s: %s\r\n", key, value)
	})
	b = fmt.Appendf(b, "\r\n")
	_, err := w.Write(b)
	return err
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", strconv.Itoa(contentLen))
	h.Set("Connection", "Close")
	h.Set("Content-type", "Text/plain")
	return *h
}
