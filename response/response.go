package response

import (
	"bytes"
	"fmt"
	"net"

	"github.com/Kahono0/mhttp/headers"
)

var VERSION_STRING = "HTTP/1.1"

type StatusCode int

type Response struct {
	Version     string
	Status      StatusCode
	Reason      string
	Conn        net.Conn
	body        bytes.Buffer
	Header      *headers.Headers
	wroteHeader bool
	written     int64
}

var ReasonPhrases = map[StatusCode]string{
	200: "OK",
}

func (r *Response) WriteHeader(status StatusCode) {
	r.Status = status
	if reason, ok := ReasonPhrases[status]; ok {
		r.Reason = reason
	} else {
		r.Reason = "Unknown Status"
	}
	r.wroteHeader = true
}

func (r *Response) Write(b []byte) (n int, err error) {
	if !r.wroteHeader {
		r.WriteHeader(200)
	}
	n, err = r.body.Write(b)
	r.written += int64(n)
	return n, err
}

func (r *Response) Body() []byte {
	return r.body.Bytes()
}

func (r *Response) Send() error {
	if !r.wroteHeader {
		r.WriteHeader(200)
	}

	contentLength := r.body.Len()
	r.Header.Set("Content-Length", fmt.Sprintf("%d", contentLength))

	statusLine := fmt.Sprintf("%s %d %s\r\n", r.Version, r.Status, r.Reason)
	_, err := r.Conn.Write([]byte(statusLine))
	if err != nil {
		return err
	}

	for key, value := range r.Header.GetAll() {
		headerLine := fmt.Sprintf("%s: %s\r\n", key, value)
		_, err := r.Conn.Write([]byte(headerLine))
		if err != nil {
			return err
		}
	}

	_, err = r.Conn.Write([]byte("\r\n"))
	if err != nil {
		return err
	}

	_, err = r.Conn.Write(r.body.Bytes())
	return err
}

func New(conn net.Conn) *Response {
	return &Response{
		Version: VERSION_STRING,
		Conn:    conn,
		body:    bytes.Buffer{},
		Header:  headers.New(),
	}
}
