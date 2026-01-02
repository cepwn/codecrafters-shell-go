package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("$ ")

		line, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			fmt.Fprintln(os.Stdout, "Error reading input:", err)
			os.Exit(1)
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		command := fields[0]
		args := fields[1:]

		switch command {
		case "exit":
			return
		case "echo":
			fmt.Println(strings.Join(args, " "))
		case "type":
			if len(args) == 0 {
				continue
			}
			cmdLookup := args[0]
			if slices.Contains([]string{"exit", "echo", "type"}, cmdLookup) {
				fmt.Printf("%s is a shell builtin\n", cmdLookup)
			} else {
				fmt.Printf("%s: not found\n", cmdLookup)
			}
		default:
			fmt.Printf("%s: command not found\n", command)
		}
	}
}
