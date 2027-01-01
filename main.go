package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println(err)
	}
	defer listener.Close()
	for {
		connection, err := listener.Accept()
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println("a connection has been made")
		linesChannel := getLinesChannel(connection)
		for line := range linesChannel {
			fmt.Printf("%s\n", line)
		}
		connection.Close()
		fmt.Println("the connection has been closed")
		listener.Close()
		os.Exit(0)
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
