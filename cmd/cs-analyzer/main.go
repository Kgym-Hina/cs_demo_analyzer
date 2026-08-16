package main

import (
	"fmt"
	"os"

	"github.com/Kgym-Hina/cs_demo_analyzer/internal/app"
)

func main() {
	if err := app.Run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
