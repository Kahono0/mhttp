package request_test

import (
	"bufio"
	"strings"
	"testing"

	"github.com/Kahono0/mhttp/request"
)

// helper to easily build *bufio.Reader
func newReader(s string) *bufio.Reader {
	return bufio.NewReader(strings.NewReader(s))
}

func TestParse_SimpleGet(t *testing.T) {
	raw := "GET / HTTP/1.1\r\nHost: example.com\r\n\r\n"
	r, err := request.Parse(newReader(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if r.Method != "GET" {
		t.Errorf("expected method GET, got %s", r.Method)
	}
	if r.URL.Path != "/" {
		t.Errorf("expected URI '/', got %s", r.URL.Path)
	}
	if r.Version != "HTTP/1.1" {
		t.Errorf("expected version HTTP/1.1, got %s", r.Version)
	}

	host, _ := r.Headers.Get("Host")
	if host != "example.com" {
		t.Errorf("expected Host 'example.com', got %q", host)
	}

	if len(r.Body) != 0 {
		t.Errorf("expected empty body, got %d bytes", len(r.Body))
	}
}

func TestParse_PostWithBody(t *testing.T) {
	raw := "" +
		"\r\n" +
		"POST /submit HTTP/1.1\r\n" +
		"Host: localhost\r\n" +
		"Content-Length: 11\r\n" +
		"Content-Type: text/plain\r\n" +
		"\r\n" +
		"hello world"

	r, err := request.Parse(newReader(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if r.Method != "POST" {
		t.Errorf("expected method POST, got %s", r.Method)
	}

	if len(r.Body) != 11 {
		t.Errorf("expected body length 11, got %d", len(r.Body))
	}

	if string(r.Body) != "hello world" {
		t.Errorf("unexpected body content: %q", string(r.Body))
	}
}

func TestParse_ExtraHeaders(t *testing.T) {
	raw := "" +
		"GET /data HTTP/1.1\r\n" +
		"Host: test\r\n" +
		"Accept: */*\r\n" +
		"User-Agent: curl/8.0.1\r\n" +
		"\r\n"

	r, err := request.Parse(newReader(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := map[string]string{
		"Host":       "test",
		"Accept":     "*/*",
		"User-Agent": "curl/8.0.1",
	}

	for k, v := range expected {
		if got, _ := r.Headers.Get(k); got != v {
			t.Errorf("expected header %q=%q, got %q", k, v, got)
		}
	}
}

func TestParse_BadRequestLine(t *testing.T) {
	raw := "BADREQUESTLINE\r\n\r\n"
	_, err := request.Parse(newReader(raw))
	if err == nil {
		t.Fatal("expected error for malformed request line, got nil")
	}
}
