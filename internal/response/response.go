package response

import (
	"errors"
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

type WriterStatus int

const (
	StatusLine WriterStatus = 1
	StatusHeader
	StatusBody
	StatusTrailers
)

type Writer struct {
	writer      io.Writer
	writerState WriterStatus
}

var wrongWriterState = errors.New("Wrong writer state")

func NewWriter(writer io.Writer) *Writer {
	return &Writer{
		writer:      writer,
		writerState: StatusLine,
	}
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	if w.writerState != StatusTrailers {
		return wrongWriterState
	}
	b := []byte{}
	h.ForEach(func(key, value string) {
		b = fmt.Appendf(b, "%s: %s\r\n", key, value)
	})
	b = fmt.Appendf(b, "\r\n")
	_, err := w.writer.Write(b)
	return err
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.writerState != StatusBody {
		return 0, wrongWriterState
	}
	if len(p) == 0 {
		return 0, nil
	}
	total := 0
	n, err := fmt.Fprintf(w.writer, "%x\r\n", len(p))
	total += n
	if err != nil {
		return total, err
	}
	n, err = w.writer.Write(p)
	total += n
	if err != nil {
		return total, err
	}
	n, err = w.writer.Write([]byte("\r\n"))
	total += n
	return total, err
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	if w.writerState != StatusBody {
		return 0, wrongWriterState
	}
	n, err := w.writer.Write([]byte("0\r\n"))
	if err != nil {
		return n, err
	}
	w.writerState = StatusTrailers
	return n, nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.writerState != StatusBody {
		return 0, wrongWriterState
	}
	return w.writer.Write(p)
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.writerState != StatusLine {
		return wrongWriterState
	}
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
	if _, err := w.writer.Write([]byte(line)); err != nil {
		return err
	}
	w.writerState = StatusHeader
	return nil
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.writerState != StatusHeader {
		return wrongWriterState
	}
	b := []byte{}
	headers.ForEach(func(key, value string) {
		b = fmt.Appendf(b, "%s: %s\r\n", key, value)
	})
	b = fmt.Appendf(b, "\r\n")
	w.writerState = StatusBody
	_, err := w.WriteBody(b)
	return err
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", strconv.Itoa(contentLen))
	h.Set("Connection", "Close")
	h.Set("Content-type", "Text/plain")
	return *h
}
