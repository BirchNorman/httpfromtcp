package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const inputFilePath = "messages.txt"

func main() {
	f, err := os.Open(inputFilePath)
	if err != nil {
		log.Fatalf("Could not open %s: %s\n", inputFilePath, err)
	}
	defer f.Close()

	linesChannel := getLinesChannel(f)

	for line := range linesChannel {
		fmt.Printf("read: %s\n", line)
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {

	linesChannel := make(chan string)
	go func() {
		defer f.Close()
		defer close(linesChannel)
		currentLine := ""
		for {
			buffer := make([]byte, 8)
			n, err := f.Read(buffer)
			if err != nil {
				if currentLine != "" {
					fmt.Printf("read: %s\n", currentLine)
					currentLine = ""
				}
				if errors.Is(err, io.EOF) {
					break
				}
				fmt.Printf("error: %s\n", err.Error())
				break
			}
			str := string(buffer[:n])
			parts := strings.Split(str, "\n")
			for i := 0; i < len(parts)-1; i++ {
				sentence := currentLine + parts[i]
				linesChannel <- sentence
				currentLine = ""
			}
			currentLine += parts[len(parts)-1]
		}
	}()
	return linesChannel
}
