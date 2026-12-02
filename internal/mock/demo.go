package mock

import (
	"maps"
	"slices"
	"strings"

	"github.com/JimWen/secfabric/internal/pkgspec"
)

// Device names are demonstration metadata only; package titles remain intact.
func demoDeviceName(pkg *pkgspec.Package) string {
	language, suffix := "zh", "（模拟）"
	product := strings.TrimSpace(pkg.Metadata.DisplayName[language])
	if product == "" {
		language, suffix = "en", " (mock)"
		product = strings.TrimSpace(pkg.Metadata.DisplayName[language])
	}
	if product == "" {
		product = pkg.Metadata.Name
	}
	vendor := pkg.Metadata.Vendor
	if pkg.Catalog != nil {
		vendor = pkg.Catalog.Vendor.Title[language]
		if vendor == "" {
			vendor = pkg.Catalog.Vendor.Title["en"]
		}
		product = trimDemoVendor(product, pkg.Catalog.Vendor.Title)
	}
	return strings.TrimSpace(vendor+" "+product) + suffix
}

func trimDemoVendor(product string, titles map[string]string) string {
	for {
		before := product
		for _, language := range []string{"zh", "en"} {
			vendor := strings.TrimSpace(titles[language])
			if vendor != "" && len(product) >= len(vendor) && strings.EqualFold(product[:len(vendor)], vendor) {
				product = strings.TrimSpace(product[len(vendor):])
			}
		}
		if product == before {
			return product
		}
	}
}

// vendorDemo constructs the existing vendor walkthrough's explicit credentials.
// Values are public mock identifiers/confirmations, never real-device defaults.
// The package schema decides which identifiers belong in encrypted storage.
func vendorDemo(values map[string]any, secretFields ...string) *DemoDeviceSpec {
	values = maps.Clone(values)
	secretFields = slices.Clone(secretFields)
	return &DemoDeviceSpec{
		Name: demoDeviceName,
		Credentials: func(pkg *pkgspec.Package, address, credential string) (map[string]any, map[string]any) {
			fields := map[string]any{"base_url": address, "tls_verify": true, "username": "demo"}
			maps.Copy(fields, values)
			for _, key := range secretFields {
				fields[key] = credential
			}
			config, secrets := map[string]any{}, map[string]any{}
			properties, _ := pkg.Connector.Credentials["properties"].(map[string]any)
			for key, value := range fields {
				field, ok := properties[key].(map[string]any)
				if !ok {
					continue
				}
				target := config
				if field["x-sf-secret"] == true {
					target = secrets
				}
				target[key] = value
			}
			return config, secrets
		},
		Labels: map[string]string{"site": "vendor-demo"},
		Probe:  true,
	}
}

func managedFirewallDemo() *DemoDeviceSpec {
	return vendorDemo(map[string]any{"block_group_enforced": true, "interface_verified": true}, "password")
}
