// Command capability regenerates the public capability dictionary reference.
package main

import (
	"log"
	"os"

	"github.com/JimWen/secfabric/internal/capability"
)

func main() {
	if err := os.WriteFile("docs/spec/capabilities-v1.md", []byte(capability.Markdown(capability.List())), 0644); err != nil {
		log.Fatal(err)
	}
}
