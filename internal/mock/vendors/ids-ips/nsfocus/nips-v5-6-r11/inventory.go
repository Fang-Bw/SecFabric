package mockvendor

import (
	"fmt"
	"net/http"
)

// NewInventory leaves New available for tests of an empty appliance.
func NewInventory(seed int64, credential string) http.Handler {
	s := New(seed, credential).(*nipsServer)
	for id := int64(1); id <= 2; id++ {
		s.entries[id] = map[string]any{"id": id, "name": fmt.Sprintf("198.51.100.%d", 200+id), "enabled": "1"}
	}
	s.next = 3
	return s
}
