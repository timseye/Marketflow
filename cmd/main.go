package main

import "marketflow/internal/adapters/web"

func main() {
	adresses := []string{"localhost:40101", "localhost:40102", "localhost:40103"}
	for _, addr := range adresses {
		go web.HandleConnection(addr)
	}
	select {}
}
