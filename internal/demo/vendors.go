package demo

import (
	"context"
	"fmt"
	"strings"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/registry"
	packagedata "github.com/JimWen/secfabric/packages"
)

// addVendors intersects the embedded optional catalog with the live mock
// registry. Package variants sharing a mock still get independent simulators.
func (s *Simulation) addVendors(ctx context.Context, reg *registry.Service, devices *device.Service) error {
	entries, err := catalog.Entries()
	if err != nil {
		return err
	}
	for _, vendor := range vendorDemos(entries, mock.List()) {
		if err := s.addVendor(ctx, reg, devices, vendor.entry, vendor.spec); err != nil {
			return fmt.Errorf("initialize vendor demo %s: %w", vendor.entry.ID, err)
		}
	}
	return nil
}

type vendorDemo struct {
	entry catalog.Entry
	spec  *mock.DemoDeviceSpec
}

func vendorDemos(entries []catalog.Entry, definitions []mock.Definition) []vendorDemo {
	registered := map[string]*mock.DemoDeviceSpec{}
	for _, definition := range definitions {
		registered[definition.ID] = definition.Demo
	}
	selected := []vendorDemo{}
	for _, entry := range entries {
		if entry.Tier == "optional" && registered[entry.Mock] != nil {
			selected = append(selected, vendorDemo{entry, registered[entry.Mock]})
		}
	}
	return selected
}

func (s *Simulation) addVendor(ctx context.Context, reg *registry.Service, devices *device.Service, entry catalog.Entry, spec *mock.DemoDeviceSpec) error {
	files, err := packagedata.Files(entry.Path)
	if err != nil {
		return err
	}
	// The same validation, offline tests, immutable storage and audit gate used
	// by catalog installation; the local bootstrap has a system actor.
	if _, err = reg.ImportSystemFiles(ctx, files); err != nil {
		return err
	}
	_, pkg, err := reg.Active(ctx, entry.Name, entry.Version)
	if err != nil {
		return err
	}
	credential, err := auth.RandomSecret()
	if err != nil {
		return err
	}
	handler, err := mock.New(entry.Mock, mock.Options{Seed: 42, Credential: credential})
	if err != nil {
		return err
	}
	address, err := s.listen(handler)
	if err != nil {
		return err
	}
	config, secrets := spec.Credentials(pkg, address, credential)
	name := spec.Name(pkg)
	labels := map[string]string{"site": "vendor-demo"}
	for key, value := range spec.Labels {
		labels[key] = value
	}
	labels["secfabric.demo"], labels["vendor"] = "true", entry.Vendor.ID
	input := device.WriteInput{Name: name, PackageName: entry.Name, PackageVersion: entry.Version,
		Config: config, Secrets: secrets, Labels: labels}
	if err = devices.InitializeDemo(ctx, input); err != nil {
		return err
	}
	s.vendors = append(s.vendors, vendorSummary(name, entry))
	return nil
}

func vendorSummary(name string, entry catalog.Entry) string {
	writes := []string{}
	for _, capability := range entry.Support.Capabilities {
		if capability.Kind == "mutation" {
			writes = append(writes, capability.ID)
		}
	}
	return fmt.Sprintf("- %s | %s@%s | %s | %s", name, entry.Name, entry.Version, entry.Verification, strings.Join(writes, ", "))
}

// VendorInstructions contains only catalog metadata, never mock credentials.
func (s *Simulation) VendorInstructions() string {
	if len(s.vendors) == 0 {
		return ""
	}
	return "多厂商联动体验 / Multi-vendor demo\n设备 / Device | 包 / Package | 验证级别 / Verification | 写能力 / Mutations\n" + strings.Join(s.vendors, "\n") +
		"\n数据查询 › 数据检索 → C2 告警 → 调查 → 封禁 IP；选择 site=vendor-demo 中支持封禁的设备。\nData queries › Data search → C2 alert → Investigate → Block IP; select supported devices at site=vendor-demo.\n" +
		"模拟配置的接口、托管组与策略确认项仅用于 mock，不代表真机验证；aTrust 踢下线不可回滚，火绒仅提交任务。\nMock compatibility, managed-group and policy confirmations do not certify real devices; aTrust kickout is irreversible and Huorong only submits tasks."
}
