package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

const inputFilePath = "messages.txt"

func main() {
	f, err := os.Open(inputFilePath)
	if err != nil {
		log.Fatalf("Could not open %s: %s\n", inputFilePath, err)
	}
	for {
		messages := make([]byte, 8)
		bytes_read, err := f.Read(messages)
		if err != nil {
			if errors.Is(err, io.EOF) {
				os.Exit(0)
			}
		}
		fmt.Printf("read: %s\n", messages[:bytes_read])
	}
}
