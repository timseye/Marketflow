package exchange

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"

	"marketflow/internal/domain/models"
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
		jsonData := scanner.Text()

		var priceData models.PriceData

		err := json.Unmarshal([]byte(jsonData), &priceData)
		if err != nil {
			fmt.Printf("Error parsing JSON: %v\n", err)
			continue
		}
		fmt.Printf("[%s] Symbol: %s, Price: %.2f\n", address, priceData.Symbol, priceData.Price)
	}
}
