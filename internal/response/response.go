package response

import "io"

type StatusCode int

const (
	StatusOk         StatusCode = 200
	StatusBadRequest StatusCode = 400
	StatusError      StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {

	return nil
}
