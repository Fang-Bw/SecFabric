// Package examples provides the demo subset of the embedded package catalog.
package examples

import packagedata "github.com/JimWen/secfabric/packages"

func DemoFiles() (map[string][]byte, error)            { return packagedata.Files("demo/demo-firewall") }
func DataFiles(name string) (map[string][]byte, error) { return packagedata.Files("demo/demo-" + name) }
