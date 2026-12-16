// TCP GOLANG listener by 0bfxgh0st*
package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
)

func listener(port int) {
	ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		//handle err
	}
	fmt.Println("listening on [any] " + strconv.Itoa(port) + " ...")
	for {
		conn, err := ln.Accept()
		if err != nil {
			//handle err
		}
		fmt.Println(conn.RemoteAddr())
		//handle data
		go func(c net.Conn) {
			buf := make([]byte, 1024)
			for {
				n, err := c.Read(buf)
				if err != nil {
					//handle err
				}
				fmt.Print(string(buf[:n]))
			}
		}(conn)
		for {
			buff := make([]byte, 1024)
			n, err := os.Stdin.Read(buff)
			if err != nil {
				//handle err
			}
			conn.Write(buff[:n])
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage go run listener.go <port>")
		return
	}
	port, _ := strconv.Atoi(os.Args[1])
	listener(port)
}
