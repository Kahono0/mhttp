package headers

import "strings"

type Headers struct {
	headers map[string]string
}

func New() *Headers {
	return &Headers{
		headers: make(map[string]string),
	}
}

func (h *Headers) Set(key, value string) {
	header, exists := h.headers[key]
	if exists {
		h.headers[key] = header + ", " + value
	} else {
		h.headers[key] = value
	}
}

func (h *Headers) Get(key string) (string, bool) {
	key = strings.ToLower(key)
	value, exists := h.headers[key]
	return value, exists
}

func (h *Headers) GetAll() map[string]string {
	return h.headers
}
