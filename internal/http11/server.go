package http11

import (
	"bufio"
	"net"
	"strings"
)

// Server is a raw-TCP HTTP/1.1 server.
type Server struct {
	Addr   string
	Router *Router
}

// ListenAndServe starts accepting connections.
func (s *Server) ListenAndServe() error {
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}
	return s.ServeListener(ln)
}

// ServeListener accepts on an existing listener.
func (s *Server) ServeListener(ln net.Listener) error {
	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go s.serveConn(conn)
	}
}

func (s *Server) serveConn(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)

	for {
		req, err := ReadRequest(r)
		if err != nil {
			return
		}
		rw := NewResponseWriter(w)
		s.Router.Serve(rw, req)
		if err := rw.FinishChunked(); err != nil {
			return
		}
		if err := rw.Flush(); err != nil {
			return
		}
		connVal := strings.ToLower(req.Headers["connection"])
		srvVal := strings.ToLower(rw.headers["connection"])
		if connVal == "close" || srvVal == "close" || req.Version == "HTTP/1.0" {
			return
		}
	}
}
