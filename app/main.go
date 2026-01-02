package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	for {
		fmt.Print("$ ")

		input, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stdout, "Error reading input:", err)
			os.Exit(1)
		}
		trimmedInput := strings.TrimSpace(input)
		splitInput := strings.Split(trimmedInput, " ")
		command := splitInput[0]
		args := splitInput[1:]

		switch command {
		case "exit":
			return
		case "echo":
			fmt.Println(strings.Join(args, " "))
		default:
			fmt.Printf("%s: command not found\n", strings.TrimSpace(command))
		}
	}
}
