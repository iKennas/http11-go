# http11-go

A minimal **HTTP/1.1 server** built on raw TCP — no `net/http`. Parses requests by hand, supports routing, static files, **keep-alive**, and **chunked** request/response bodies.

Built to understand how HTTP/1.1 works on the wire before reaching for the standard library.

## Run

```bash
go build -o http11-go ./cmd/http11-go
./http11-go :8080 .
```

## Endpoints

| Path | Description |
|------|-------------|
| `/` | Plain-text greeting |
| `/echo?msg=hi` | Query echo |
| `/chunked` | Chunked transfer-encoding response |
| `/static/*` | Static files from the configured root |

```bash
curl -v http://localhost:8080/
curl -v http://localhost:8080/chunked
curl "http://localhost:8080/echo?msg=hello"
```

Send a chunked POST:

```bash
printf 'POST /upload HTTP/1.1\r\nHost: localhost\r\nTransfer-Encoding: chunked\r\n\r\n5\r\nhello\r\n0\r\n\r\n' | nc localhost 8080
```

## Layout

```
cmd/http11-go/        CLI entrypoint
internal/http11/      Request parser, router, static files, server loop
```

## Tests

```bash
go test ./...
```

## License

MIT — see [LICENSE](LICENSE).
