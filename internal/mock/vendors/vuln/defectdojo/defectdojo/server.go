package mockvendor

import (
	_ "embed"
	"github.com/JimWen/secfabric/internal/mock/vendors/b4assetid"
	"net/http"
)

//go:embed fixture.json
var fixture []byte

// New serves independently authored synthetic protocol fixtures.
func New(seed int64, credential string) http.Handler { return b4assetid.New(fixture, credential) }
