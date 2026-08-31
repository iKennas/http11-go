package http11

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

// ResponseWriter writes HTTP/1.1 responses.
type ResponseWriter struct {
	w       *bufio.Writer
	status  int
	wrote   bool
	headers map[string]string
	chunked bool
}

// NewResponseWriter creates a response writer for conn.
func NewResponseWriter(w *bufio.Writer) *ResponseWriter {
	return &ResponseWriter{
		w:       w,
		status:  200,
		headers: make(map[string]string),
	}
}

// Header returns response headers (keys stored lowercase).
func (rw *ResponseWriter) Header() map[string]string {
	return rw.headers
}

// WriteHeader sends the status line and headers.
func (rw *ResponseWriter) WriteHeader(status int) {
	if rw.wrote {
		return
	}
	rw.status = status
	rw.wrote = true

	if _, ok := rw.headers["content-type"]; !ok {
		rw.headers["content-type"] = "text/plain; charset=utf-8"
	}
	if _, ok := rw.headers["connection"]; !ok {
		rw.headers["connection"] = "keep-alive"
	}

	fmt.Fprintf(rw.w, "HTTP/1.1 %d %s\r\n", status, statusText(status))
	for k, v := range rw.headers {
		fmt.Fprintf(rw.w, "%s: %s\r\n", canonicalHeader(k), v)
	}
	fmt.Fprintf(rw.w, "\r\n")
}

// Write sends a body with Content-Length.
func (rw *ResponseWriter) Write(p []byte) (int, error) {
	if !rw.wrote {
		rw.headers["content-length"] = strconv.Itoa(len(p))
		rw.WriteHeader(200)
	}
	return rw.w.Write(p)
}

// WriteChunked enables chunked transfer encoding and writes the status.
func (rw *ResponseWriter) WriteChunked(status int) {
	if rw.wrote {
		return
	}
	rw.status = status
	rw.wrote = true
	rw.chunked = true
	rw.headers["transfer-encoding"] = "chunked"
	if _, ok := rw.headers["connection"]; !ok {
		rw.headers["connection"] = "keep-alive"
	}
	fmt.Fprintf(rw.w, "HTTP/1.1 %d %s\r\n", status, statusText(status))
	for k, v := range rw.headers {
		fmt.Fprintf(rw.w, "%s: %s\r\n", canonicalHeader(k), v)
	}
	fmt.Fprintf(rw.w, "\r\n")
}

// WriteChunk writes one chunk in chunked encoding.
func (rw *ResponseWriter) WriteChunk(p []byte) error {
	if !rw.chunked {
		return fmt.Errorf("chunked encoding not enabled")
	}
	fmt.Fprintf(rw.w, "%x\r\n", len(p))
	if _, err := rw.w.Write(p); err != nil {
		return err
	}
	_, err := io.WriteString(rw.w, "\r\n")
	return err
}

// FinishChunked writes the terminating zero chunk.
func (rw *ResponseWriter) FinishChunked() error {
	if !rw.chunked {
		return nil
	}
	_, err := io.WriteString(rw.w, "0\r\n\r\n")
	return err
}

// Flush flushes the underlying writer.
func (rw *ResponseWriter) Flush() error {
	return rw.w.Flush()
}

func statusText(code int) string {
	switch code {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 204:
		return "No Content"
	case 301:
		return "Moved Permanently"
	case 400:
		return "Bad Request"
	case 404:
		return "Not Found"
	case 405:
		return "Method Not Allowed"
	case 500:
		return "Internal Server Error"
	default:
		return "Status"
	}
}

func canonicalHeader(key string) string {
	parts := make([]string, 0)
	for _, p := range splitHeader(key) {
		if p == "" {
			continue
		}
		parts = append(parts, capitalize(p))
	}
	if len(parts) == 0 {
		return key
	}
	out := parts[0]
	for i := 1; i < len(parts); i++ {
		out += "-" + parts[i]
	}
	return out
}

func splitHeader(s string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '-' {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	b := []byte(s)
	if b[0] >= 'a' && b[0] <= 'z' {
		b[0] -= 'a' - 'A'
	}
	return string(b)
}
