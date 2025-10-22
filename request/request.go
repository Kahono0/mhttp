package request

import (
	"fmt"
	"net/url"

	"github.com/Kahono0/mhttp/headers"
)

var VERSION_STRING = "HTTP/1.1"

type Method string

const (
	GET    Method = "GET"
	POST   Method = "POST"
	PUT    Method = "PUT"
	PATCH  Method = "PATCH"
	DELETE Method = "DELETE"
)

func methodFromStr(m string) (Method, error) {
	switch m {
	case "GET":
		return GET, nil
	case "POST":
		return POST, nil
	case "PUT":
		return PUT, nil
	case "PATCH":
		return PATCH, nil
	case "DELETE":
		return DELETE, nil
	default:
		return "", fmt.Errorf("Unsuported HTTP Method")
	}
}

type Request struct {
	Method  Method
	URL     *url.URL
	Version string
	Headers *headers.Headers
	Body    []byte
}

func New() *Request {
	return &Request{
		Headers: headers.New(),
	}
}
