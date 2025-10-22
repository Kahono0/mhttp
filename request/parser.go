package request

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/url"
)

type ParserState int

const (
	STATE_REQUEST_LINE ParserState = iota
	STATE_HEADERS
	STATE_BODY
	STATE_DONE
)

func (s ParserState) String() string {
	switch s {
	case STATE_REQUEST_LINE:
		return "REQUEST_LINE"
	case STATE_HEADERS:
		return "HEADERS"
	case STATE_BODY:
		return "BODY"
	case STATE_DONE:
		return "DONE"
	default:
		return "UNKNOWN"
	}
}

func Parse(rd *bufio.Reader) (*Request, error) {
	state := STATE_REQUEST_LINE
	request := New()

	var line bytes.Buffer

	for state != STATE_DONE {
		// if now parsing body, we don't need to populate the line buffer
		if state == STATE_BODY {
			if err := parseBody(rd, request); err != nil {
				return nil, fmt.Errorf("error parsing body")
			}
			state = STATE_DONE
			continue
		}

		b, err := rd.ReadByte()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}

		if b != '\r' {
			line.WriteByte(b)
			continue
		}

		nxt, err := rd.ReadByte()
		if err != nil {
			return nil, err
		}
		if nxt != '\n' {
			return nil, fmt.Errorf("expected LF after CR")
		}

		data := line.Bytes()
		line.Reset()

		switch state {
		case STATE_REQUEST_LINE:
			// if data is empty, we should ignore until we reach the beginning of request line
			if len(data) == 0 {
				continue
			}

			method, uri, err := parseRequestLine(data)
			if err != nil {
				return nil, err
			}
			request.Method = method
			url, err := url.ParseRequestURI(uri)
			if err != nil {
				return nil, fmt.Errorf("invalid request URI: %s", uri)
			}
			request.URL = url
			//request.URI = url.ParseRequestURI(uri)
			request.Version = VERSION_STRING
			state = STATE_HEADERS

		case STATE_HEADERS:
			// if data is empty, we have reached the end of headers
			if len(data) == 0 {
				state = STATE_BODY
				continue
			}
			key, value, err := parseHeader(data)
			if err != nil {
				return nil, err
			}
			request.Headers.Set(key, value)
		}
	}

	return request, nil

}

func parseRequestLine(data []byte) (method Method, uri string, err error) {
	parts := bytes.SplitN(data, []byte(" "), 3)
	if len(parts) != 3 {
		return "", "", fmt.Errorf("malformed request line")
	}

	if string(parts[2]) != VERSION_STRING {
		return "", "", fmt.Errorf("unsupported HTTP version: %s", string(parts[2]))
	}

	method, err = methodFromStr(string(parts[0]))
	if err != nil {
		return "", "", err
	}

	uri = string(parts[1])

	return
}

func parseHeader(data []byte) (string, string, error) {
	parts := bytes.SplitN(data, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("malformed header line")
	}

	key := string(bytes.ToLower(parts[0]))
	value := string(bytes.TrimSpace(parts[1]))

	return key, value, nil
}

func parseBody(r *bufio.Reader, request *Request) error {
	// if the request should have a body, it should contain a content-length header (or transfer-encoding)
	// TODO: support transer-encoding
	contentLengthStr, found := request.Headers.Get("content-length")
	if !found {
		return nil
	}

	var contentLength int
	_, err := fmt.Sscanf(contentLengthStr, "%d", &contentLength)
	if err != nil {
		return fmt.Errorf("invalid Content-Length: %s", contentLengthStr)
	}

	// read the body as indicated by content-length
	body := make([]byte, contentLength)
	_, err = io.ReadFull(r, body)
	if err != nil {
		return fmt.Errorf("failed to read body: %v", err)
	}

	request.Body = body
	return nil
}
