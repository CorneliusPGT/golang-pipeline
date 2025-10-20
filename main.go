package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Error")
		os.Exit(1)
	}

	port := fmt.Sprintf(":%s", os.Args[1])

	listener, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Println("failed to create listener", err)
		os.Exit(1)
	}
	defer listener.Close()
	fmt.Println("Listening ", listener.Addr())

	for {
		conn, err := listener.Accept()

		if err != nil {
			fmt.Println("Failed to accept", err)
			continue
		}

		go handleCon(conn)
	}
}

func handleCon(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	for {
		bytes, err := reader.ReadBytes(byte('\n'))
		if err != nil {
			if err != io.EOF {
				fmt.Println("Failed to read data")
			}
			return
		}

		fmt.Printf("request: %s", bytes)
		line := fmt.Sprintf("Echo: %s", bytes)
		fmt.Printf("responses: %s", line)

		_, err = conn.Write([]byte(line))
		if err != nil {
			fmt.Println("Failde", err)
			return
		}
	}
}
