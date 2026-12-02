package mockvendor

import (
	"fmt"
	"net/http"
)

// NewInventory starts with neutral domain policies; mutation targets stay absent.
func NewInventory(seed int64, credential string) http.Handler {
	s := New(seed, credential).(*server)
	for i := 1; i <= 2; i++ {
		s.block = append(s.block, map[string]any{"id": fmt.Sprintf("m1-domain-%d", i), "type": 2, "block_content": fmt.Sprintf("m1-%d.example.test", i), "end_time": 0})
	}
	return s
}
