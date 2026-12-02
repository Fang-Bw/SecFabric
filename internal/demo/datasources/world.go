// Package datasources preserves the R9 API for existing test fixtures and callers.
// New simulators are created by internal/mock's package-keyed registry.
package datasources

import vendor "github.com/JimWen/secfabric/internal/mock/vendors/demo/datasources"

type Options = vendor.Options
type Host = vendor.Host
type Server = vendor.Server

var Names = append([]string(nil), vendor.Names...)
var New = vendor.New
var World = vendor.World
var Generate = vendor.Generate
var Canonical = vendor.Canonical
var VendorRow = vendor.VendorRow
