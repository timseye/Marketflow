package exchange

import (
	"bufio"
	"fmt"
	"net"
)

func HandleConnection(address string) {
	conn, err := net.Dial("tcp", address)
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
