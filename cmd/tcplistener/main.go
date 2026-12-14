package main

import (
	"fmt"
	"net"

	"github.com/srbelk/httpServer/internal/request"
)

func main() {
	l, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println("error discovering port:", err)
		return
	}

	defer l.Close()

	for {
		c, err := l.Accept()
		if err != nil {
			fmt.Println("error accepting connection:", err)
			return
		}

		r, err := request.RequestFromReader(c)
		if err != nil {
			return
		}

		fmt.Printf("Request line:\n- Method: %s\n- Target: %s\n- Version: %s\nHeaders:\n", r.RequestLine.Method, r.RequestLine.RequestTarget, r.RequestLine.HttpVersion)

		for k, v := range r.Headers {
			fmt.Printf("- %v: %v\n", k, v)
		}
	}
}
