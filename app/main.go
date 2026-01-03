package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	builtins := map[string]struct{}{
		"exit": {},
		"echo": {},
		"type": {},
	}

	for {
		fmt.Print("$ ")

		line, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println()
				return
			}
			fmt.Fprintln(os.Stderr, "error reading input:", err)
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
				fmt.Fprintln(os.Stderr, "type: missing operand")
				continue
			}
			cmdLookup := args[0]
			if _, ok := builtins[cmdLookup]; ok {
				fmt.Printf("%s is a shell builtin\n", cmdLookup)
			} else {
				if found := checkPath(cmdLookup); !found {
					fmt.Printf("%s: not found\n", cmdLookup)
				}
			}
		default:
			fmt.Printf("%s: command not found\n", command)
		}
	}
}

func checkPath(cmdLookup string) bool {
	path := os.Getenv("PATH")
	directories := strings.SplitSeq(path, ":")
	found := false
	for dir := range directories {
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, file := range files {
			if cmdLookup == file.Name() && !file.IsDir() {
				info, err := file.Info()
				if err != nil {
					continue
				}
				if info.Mode()&0111 != 0 {
					fullFilePath := fmt.Sprintf("%s/%s", dir, file.Name())
					fmt.Printf("%s is %s\n", cmdLookup, fullFilePath)
					found = true
					break
				} else {
					continue
				}
			} else {
				continue
			}
		}
		if found {
			break
		}
	}
	return found
}
