package http11

import "strings"

// HandlerFunc handles an HTTP request.
type HandlerFunc func(rw *ResponseWriter, req *Request)

// Router maps method+path patterns to handlers.
type Router struct {
	routes []route
}

type route struct {
	method  string
	pattern string
	handler HandlerFunc
}

// NewRouter creates an empty router.
func NewRouter() *Router {
	return &Router{}
}

// Handle registers a handler for method and path.
func (rt *Router) Handle(method, pattern string, h HandlerFunc) {
	rt.routes = append(rt.routes, route{
		method:  strings.ToUpper(method),
		pattern: pattern,
		handler: h,
	})
}

// GET registers a GET handler.
func (rt *Router) GET(pattern string, h HandlerFunc) {
	rt.Handle("GET", pattern, h)
}

// POST registers a POST handler.
func (rt *Router) POST(pattern string, h HandlerFunc) {
	rt.Handle("POST", pattern, h)
}

// Serve dispatches the request to a matching handler.
func (rt *Router) Serve(rw *ResponseWriter, req *Request) {
	for _, r := range rt.routes {
		if r.method != req.Method {
			continue
		}
		if matchPath(r.pattern, req.Path) {
			r.handler(rw, req)
			return
		}
	}
	rw.WriteHeader(404)
	rw.Write([]byte("404 Not Found\n"))
}

func matchPath(pattern, path string) bool {
	if pattern == path {
		return true
	}
	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "/*")
		return path == prefix || strings.HasPrefix(path, prefix+"/")
	}
	return false
}
