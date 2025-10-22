package mhttp

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"github.com/Kahono0/mhttp/request"
	"github.com/Kahono0/mhttp/response"
)

type Server struct {
	Addr     string
	mu       sync.Mutex
	handlers map[string]func(w *response.Response, r *request.Request)
}

func NewServer(addr string) *Server {
	_, err := net.ResolveTCPAddr("tcp", addr)
	if err != nil {
		log.Fatalf("Invalid address %s: %v", addr, err)
	}
	return &Server{
		Addr:     addr,
		handlers: make(map[string]func(w *response.Response, r *request.Request)),
	}
}

func (s *Server) HandleFunc(path string, handler func(w *response.Response, r *request.Request)) {
	s.handlers[path] = handler
}

func (s *Server) ListenAndServe() error {
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", s.Addr, err)
	}

	defer ln.Close()

	log.Println("Server is listening on ", s.Addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	start := time.Now()
	rd := bufio.NewReader(conn)
	req, err := request.Parse(rd)
	if err != nil {
		handleError(conn, err)
		return
	}

	res := response.New(conn)

	s.mu.Lock()
	handler, exists := s.handlers[req.URL.Path]
	s.mu.Unlock()
	if !exists {
		handleNotFound(conn)
		elapsed := time.Since(start)
		log.Printf("%s %s %d %s", req.Method, req.URL.Path, res.Status, elapsed)
		return
	}

	handler(res, req)

	err = res.Send()
	if err != nil {
		log.Printf("Failed to send response: %v", err)
	}

	elapsed := time.Since(start)
	log.Printf("%s %s %d %s", req.Method, req.URL.Path, res.Status, elapsed)
}

func handleError(conn net.Conn, err error) {
	conn.Write([]byte("HTTP/1.1 400 Bad Request\r\n\r\n"))
	log.Printf("Error: %v", err)
}

func handleNotFound(conn net.Conn) {
	body := []byte("404 Not Found")
	fmt.Fprintf(conn, "HTTP/1.1 404 Not Found\r\n")
	fmt.Fprintf(conn, "Content-Type: text/plain; charset=utf-8\r\n")
	fmt.Fprintf(conn, "Content-Length: %d\r\n", len(body))
	fmt.Fprintf(conn, "Connection: close\r\n")
	fmt.Fprintf(conn, "\r\n") // blank line
	conn.Write(body)
}
