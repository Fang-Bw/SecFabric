// Package migrations holds the versioned platform metadata schema.
package migrations

import "embed"

// Files contains both supported SQL dialects.
//
//go:embed sqlite/*.sql postgres/*.sql
var Files embed.FS
