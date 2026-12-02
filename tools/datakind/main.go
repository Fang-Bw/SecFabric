// Command datakind regenerates the public data dictionary reference.
package main

import (
	"log"
	"os"

	"github.com/JimWen/secfabric/internal/datakind"
)

func main() {
	k, err := datakind.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err = os.WriteFile("docs/spec/data-kinds-v1.md", []byte(datakind.Markdown(k)), 0644); err != nil {
		log.Fatal(err)
	}
}
