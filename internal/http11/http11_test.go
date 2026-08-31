package http11_test

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/iKennas/http11-go/internal/http11"
)

func TestReadRequestSimple(t *testing.T) {
	raw := "GET /hello?x=1 HTTP/1.1\r\nHost: localhost\r\n\r\n"
	req, err := http11.ReadRequest(bufio.NewReader(strings.NewReader(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != "GET" || req.Path != "/hello" || req.Query.Get("x") != "1" {
		t.Fatalf("unexpected request: %+v", req)
	}
}

func TestReadRequestChunked(t *testing.T) {
	raw := "POST /upload HTTP/1.1\r\nTransfer-Encoding: chunked\r\n\r\n" +
		"5\r\nhello\r\n" +
		"6\r\n world\r\n" +
		"0\r\n\r\n"
	req, err := http11.ReadRequest(bufio.NewReader(strings.NewReader(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if string(req.Body) != "hello world" {
		t.Fatalf("body = %q", req.Body)
	}
}

func TestRouterMatch(t *testing.T) {
	rt := http11.NewRouter()
	rt.GET("/api/*", func(rw *http11.ResponseWriter, req *http11.Request) {
		rw.Write([]byte("api"))
	})
	rt.GET("/ping", func(rw *http11.ResponseWriter, req *http11.Request) {
		rw.Write([]byte("pong"))
	})

	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	rw := http11.NewResponseWriter(w)
	rt.Serve(rw, &http11.Request{Method: "GET", Path: "/ping"})
	rw.Flush()
	if !strings.Contains(buf.String(), "pong") {
		t.Fatalf("response: %s", buf.String())
	}
}

func TestChunkedResponse(t *testing.T) {
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	rw := http11.NewResponseWriter(w)
	rw.WriteChunked(200)
	_ = rw.WriteChunk([]byte("abc"))
	_ = rw.WriteChunk([]byte("def"))
	_ = rw.FinishChunked()
	rw.Flush()
	out := buf.String()
	if !strings.Contains(out, "Transfer-Encoding: chunked") {
		t.Fatalf("missing chunked header: %s", out)
	}
	if !strings.Contains(out, "3\r\nabc\r\n") {
		t.Fatalf("missing chunk: %s", out)
	}
}

func TestKeepAlive(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	rt := http11.NewRouter()
	rt.GET("/ok", func(rw *http11.ResponseWriter, req *http11.Request) {
		rw.Write([]byte("ok\n"))
	})
	srv := &http11.Server{Router: rt}
	go srv.ServeListener(ln)

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))

	br := bufio.NewReader(conn)
	for i := 0; i < 2; i++ {
		if _, err := io.WriteString(conn, "GET /ok HTTP/1.1\r\nHost: t\r\nConnection: keep-alive\r\n\r\n"); err != nil {
			t.Fatal(err)
		}
		resp, err := br.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(resp, "200") {
			t.Fatalf("bad status: %s", resp)
		}
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				t.Fatal(err)
			}
			if line == "\r\n" {
				break
			}
		}
		body, err := br.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if body != "ok\n" {
			t.Fatalf("body = %q", body)
		}
	}
}

func TestStaticDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/hi.txt", []byte("static-content"), 0644); err != nil {
		t.Fatal(err)
	}
	h := http11.StaticDir(dir, "/static")
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	rw := http11.NewResponseWriter(w)
	h(rw, &http11.Request{Method: "GET", Path: "/static/hi.txt"})
	rw.Flush()
	if !strings.Contains(buf.String(), "static-content") {
		t.Fatalf("response: %s", buf.String())
	}
}
