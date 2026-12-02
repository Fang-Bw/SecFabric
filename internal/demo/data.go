package demo

import (
	"context"
	"strings"

	examples "github.com/JimWen/secfabric/examples/packages"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/demo/datasources"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/registry"
)

func (s *Simulation) addDataSources(ctx context.Context, reg *registry.Service, devices *device.Service) error {
	for _, name := range datasources.Names {
		files, err := examples.DataFiles(name)
		if err != nil {
			return err
		}
		imported, err := reg.ImportSystemFiles(ctx, files)
		if err != nil {
			return err
		}
		if err = s.addDataSource(ctx, devices, name, imported.Package.Version, false); err != nil {
			return err
		}
		if name == "ndr" {
			if err = s.addDataSource(ctx, devices, name, imported.Package.Version, true); err != nil {
				return err
			}
		}
	}
	return nil
}
func (s *Simulation) addDataSource(ctx context.Context, devices *device.Service, name, version string, fault bool) error {
	credential, err := auth.RandomSecret()
	if err != nil {
		return err
	}
	faultMode := "none"
	if fault {
		faultMode = "error"
	}
	handler, err := mock.New("demo/demo-"+name, mock.Options{Seed: 42, Credential: credential, Fault: faultMode})
	if err != nil {
		return err
	}
	address, err := s.listen(handler)
	if err != nil {
		return err
	}
	legacyName := "demo-" + name
	deviceName := "secfabric " + strings.ToUpper(name)
	if fault {
		legacyName += "-fault"
		deviceName += " 故障"
	}
	deviceName += "（模拟）"
	return devices.InitializeDemo(ctx, device.WriteInput{Name: deviceName, PackageName: "demo-" + name, PackageVersion: version, Config: map[string]any{"base_url": address, "username": "demo"}, Secrets: map[string]any{"credential": credential}, Labels: map[string]string{"secfabric.demo": "true", "secfabric.demo.key": legacyName, "site": "data-demo", "source": name}})
}
