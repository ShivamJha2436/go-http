package server

import (
	"net"
)

func HelloHandler(conn net.Conn, req *Request) {
	resp := &Response{
		StatusCode: 200,
		StatusText: "OK",
		Body:       "Hello from go-http!\n",
	}
	WriteResponse(conn, resp)
}

func NotFoundHandler(conn net.Conn, req *Request) {
	resp := &Response{
		StatusCode: 404,
		StatusText: "Not Found",
		Body:       "404 page not found\n",
	}
	WriteResponse(conn, resp)
}
