package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var builtins = map[string]struct{}{
	"exit": {},
	"echo": {},
	"type": {},
	"pwd":  {},
}

func main() {
	reader := bufio.NewReader(os.Stdin)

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
		command, args := parseLine(line)
		if command == "" {
			continue
		}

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
			} else if path, ok := checkPath(cmdLookup); ok {
				fmt.Printf("%s is %s\n", cmdLookup, path)
			} else {
				fmt.Printf("%s: not found\n", cmdLookup)

			}
		case "pwd":
			dir, err := os.Getwd()
			if err != nil {
				fmt.Fprintln(os.Stderr, "error getting current directory:", err)
			} else {
				fmt.Println(dir)
			}
		case "cd":
			dir := args[0]
			if dir == "~" {
				dir = os.Getenv("HOME")
			}
			if err := os.Chdir(dir); err != nil {
				fmt.Fprintf(os.Stderr, "cd: %s: No such file or directory\n", dir)
			}
		default:
			if _, ok := checkPath(command); ok {
				cmd := exec.Command(command, args...)
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				if err := cmd.Run(); err != nil {
					fmt.Fprintln(os.Stderr, "error running command:", err)
				}
			} else {
				fmt.Printf("%s: command not found\n", command)
			}
		}
	}
}

func checkPath(cmd string) (string, bool) {
	dirs := filepath.SplitList(os.Getenv("PATH"))
	for _, dir := range dirs {
		full := filepath.Join(dir, cmd)
		info, err := os.Stat(full)
		if err != nil {
			continue
		}
		if info.IsDir() {
			continue
		}
		if info.Mode()&0111 != 0 {
			return full, true
		}
	}
	return "", false
}

func parseLine(line string) (string, []string) {
	line = strings.TrimSpace(line)
	if len(line) == 0 {
		return "", []string{}
	}
	insideSingleQuotes := false
	var currentArg strings.Builder
	command := ""
	args := []string{}

	for _, ch := range line {
		if ch == '\'' {
			insideSingleQuotes = !insideSingleQuotes
		} else if ch == ' ' {
			if !insideSingleQuotes {
				arg := currentArg.String()
				if command == "" {
					command = arg
				} else if len(arg) > 0 {
					args = append(args, arg)
				}
				currentArg.Reset()
			} else {
				currentArg.WriteRune(ch)
			}
		} else {
			currentArg.WriteRune(ch)
		}
	}

	arg := currentArg.String()
	if command == "" {
		command = arg
	} else if len(arg) > 0 {
		args = append(args, arg)
	}

	return command, args
}
