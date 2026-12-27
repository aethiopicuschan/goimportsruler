package main

import (
	"fmt"
	"os"

	"github.com/aethiopicuschan/goimportsruler/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Errorf("Error: %v", err)
		os.Exit(1)
	}
}
