// Package firewall retains the R9 API; implementations live in the mock registry.
package firewall

import vendor "github.com/JimWen/secfabric/internal/mock/vendors/demo/firewall"

type Faults = vendor.Faults
type Options = vendor.Options
type Entry = vendor.Entry
type Firewall = vendor.Firewall

var New = vendor.New
