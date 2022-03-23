package main

import (
	"fmt"
	"monkey-interpreter/repl"
	"os"
	"os/user"
)

func main() {
	user, err := user.Current()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Hello, %s! This is Monkey Programming Language (MPL)!\n", user.Username)
	fmt.Printf("Type any commands here...\n")

	repl.Start(os.Stdin, os.Stdout)
}
