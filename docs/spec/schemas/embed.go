// Package schemas embeds the published SFP v1 schemas; validation uses the same
// files that package authors consume. No network schema resolution is allowed.
package schemas

import "embed"

//go:embed *.schema.json
var Files embed.FS
