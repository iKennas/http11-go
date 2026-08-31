package http11

import (
	"bufio"
	"errors"
	"io"
	"net/url"
	"strconv"
	"strings"
)

// Request is a parsed HTTP/1.1 request.
type Request struct {
	Method  string
	Path    string
	Query   url.Values
	Version string
	Headers map[string]string
	Body    []byte
}

// ReadRequest parses an HTTP/1.1 request from r.
func ReadRequest(r *bufio.Reader) (*Request, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimSpace(line)
	parts := strings.SplitN(line, " ", 3)
	if len(parts) != 3 {
		return nil, errors.New("malformed request line")
	}
	method, rawPath, version := parts[0], parts[1], parts[2]
	if version != "HTTP/1.1" && version != "HTTP/1.0" {
		return nil, errors.New("unsupported HTTP version")
	}

	u, err := url.ParseRequestURI(rawPath)
	if err != nil {
		return nil, err
	}

	req := &Request{
		Method:  method,
		Path:    u.Path,
		Query:   u.Query(),
		Version: version,
		Headers: make(map[string]string),
	}
	if req.Path == "" {
		req.Path = "/"
	}

	for {
		hline, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		hline = strings.TrimSpace(hline)
		if hline == "" {
			break
		}
		colon := strings.Index(hline, ":")
		if colon < 0 {
			return nil, errors.New("malformed header")
		}
		key := strings.TrimSpace(hline[:colon])
		val := strings.TrimSpace(hline[colon+1:])
		req.Headers[strings.ToLower(key)] = val
	}

	te := strings.ToLower(req.Headers["transfer-encoding"])
	if strings.Contains(te, "chunked") {
		body, err := readChunkedBody(r)
		if err != nil {
			return nil, err
		}
		req.Body = body
		return req, nil
	}

	if cl := req.Headers["content-length"]; cl != "" {
		n, err := strconv.Atoi(cl)
		if err != nil || n < 0 {
			return nil, errors.New("invalid content-length")
		}
		if n > 0 {
			body := make([]byte, n)
			if _, err := io.ReadFull(r, body); err != nil {
				return nil, err
			}
			req.Body = body
		}
	}

	return req, nil
}

func readChunkedBody(r *bufio.Reader) ([]byte, error) {
	var out []byte
	for {
		sizeLine, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		sizeLine = strings.TrimSpace(sizeLine)
		// strip chunk extensions
		if idx := strings.Index(sizeLine, ";"); idx >= 0 {
			sizeLine = sizeLine[:idx]
		}
		size, err := strconv.ParseInt(sizeLine, 16, 64)
		if err != nil {
			return nil, err
		}
		if size == 0 {
			// consume trailing headers after final chunk
			for {
				line, err := r.ReadString('\n')
				if err != nil {
					return nil, err
				}
				if strings.TrimSpace(line) == "" {
					break
				}
			}
			return out, nil
		}
		chunk := make([]byte, size)
		if _, err := io.ReadFull(r, chunk); err != nil {
			return nil, err
		}
		out = append(out, chunk...)
		if _, err := r.ReadString('\n'); err != nil { // CRLF after chunk
			return nil, err
		}
	}
}
