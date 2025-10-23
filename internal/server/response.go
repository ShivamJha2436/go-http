package server

import (
	"fmt"
	"net"
)

type Response struct {
	StatusCode int
	StatusText string
	Headers    map[string]string
	Body       string
}

// WriteResponse writes a response to the connection
func WriteResponse(conn net.Conn, resp *Response) error {
	if resp.Headers == nil {
		resp.Headers = make(map[string]string)
	}

	// Required headers
	if _, ok := resp.Headers["Content-Length"]; !ok {
		resp.Headers["Content-Length"] = fmt.Sprintf("%d", len(resp.Body))
	}
	if _, ok := resp.Headers["Content-Type"]; !ok {
		resp.Headers["Content-Type"] = "text/plain"
	}

	// Write status line
	fmt.Fprintf(conn, "HTTP/1.1 %d %s\r\n", resp.StatusCode, resp.StatusText)

	// Write headers
	for k, v := range resp.Headers {
		fmt.Fprintf(conn, "%s: %s\r\n", k, v)
	}

	// Blank line to end headers
	fmt.Fprint(conn, "\r\n")

	// Write body
	fmt.Fprint(conn, resp.Body)

	return nil
}
