package server

import (
	"net"
)

type HandlerFunc func(conn net.Conn, req *Request)

type Router struct {
	routes map[string]HandlerFunc
}

func NewRouter() *Router {
	return &Router{
		routes: make(map[string]HandlerFunc),
	}
}

func (r *Router) Handle(path string, handler HandlerFunc) {
	r.routes[path] = handler
}

func (r *Router) GetHandler(path string) HandlerFunc {
	if h, ok := r.routes[path]; ok {
		return h
	}
	return nil
}
