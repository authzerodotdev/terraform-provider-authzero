package main

import (
	"fmt"
	"os"

	"authzero.dev/terraform-provider-authzero/internal/pages"
)

func main() {
	if err := pages.Write("."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
