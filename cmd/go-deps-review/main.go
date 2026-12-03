// Command go-deps-review performs offline reviews of Go module files.
package main

import (
	"os"

	"github.com/Trysac/sk007-go-deps-review"
)

func main() {
	os.Exit(godepsreview.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
