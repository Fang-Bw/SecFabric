package sangfor

import (
	"fmt"
	"net/http"
)

// NewInventory adds neutral managed objects for read/removal demonstrations.
// The empty-state constructors and the response story's targets stay unchanged.
func NewInventory(version string, seed int64, credential string) http.Handler {
	s := New(seed, credential).(*server)
	if version == "35r1" || version == "95" {
		s = NewVersion(version, seed, credential).(*server)
	}
	s.groups[0] = group("story-deny", "198.51.100.201")
	for i := 201; i <= 251; i++ {
		row := entry(fmt.Sprintf("198.51.100.%d", i), "BLACK")
		row["description"] = "secfabric:managed"
		s.entries = append(s.entries, row)
	}
	return s
}
