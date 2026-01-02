package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
)

var hadError = false

func report_interpreter_error(line int, loc, msg string) {
	fmt.Fprintln(os.Stderr, "[line "+strconv.Itoa(line)+"] Error"+loc+": "+msg)
}

func interpreter_error(line int, loc, msg string) {
	report_interpreter_error(line, "", msg)
}

func run(source string) {
	scanner := Scanner{source: source}
	scanner.scanTokens()
	fmt.Println(scanner.tokens)
}

func runPrompt() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("EOF (CTRL+D)")
				break
			}
			fmt.Println("Error reading line")
		}

		run(line)
		hadError = false
	}
}

func runFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	run(string(data))
	if hadError {
		os.Exit(65)
	}
	return nil
}

func main() {
	args := os.Args[1:]
	if len(args) > 1 {
		fmt.Println("Usage: jlox [script]")
		os.Exit(64)
	} else if len(args) == 1 {
		fmt.Println("Running file: ", args[0])
		runFile(args[0])
	} else {
		runPrompt()
	}

	fmt.Println(args)

}
