package main

import (
	"bufio"
	"fmt"
	"net"
)

func main() {
	adresses := []string{"localhost:40101", "localhost:40202", "localhost:40303"}
	for _, addr := range adresses {
		go handleConnection(addr)
	}
	select {}
}

func handleConnection(address string) {
	conn, err := net.Dial("tcp", "localhost:40101")
	if err != nil {
		fmt.Println("Error connecting:", err)
		return
	}
	defer conn.Close()

	fmt.Printf("Connected to %s\n", address)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		fmt.Printf("[%s] %s\n", address, scanner.Text())
	}
}
