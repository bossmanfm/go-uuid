package main

import (
	"crypto/rand"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go-uuid <count>")
		os.Exit(1)
	}

	count := 1
	fmt.Sscanf(os.Args[1], "%d", &count)

	for i := 0; i < count; i++ {
		uuid := generateUUID()
		fmt.Println(uuid)
	}
}

func generateUUID() string {
	b := make([]byte, 16)
	rand.Read(b)

	// Set version (4) and variant
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
