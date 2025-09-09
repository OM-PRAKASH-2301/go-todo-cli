package main

import (
	"fmt"
	"go-todo-cli/internal/cli"
	"os"
)

func main() {

	if err := cli.Run(os.Args); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
