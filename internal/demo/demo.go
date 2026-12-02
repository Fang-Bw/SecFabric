// Package demo hosts loopback simulators and seeds an idempotent demo.
package demo

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	examples "github.com/JimWen/secfabric/examples/packages"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/google/uuid"
)

// Options selects the simulator fleet. FaultDevice is a one-based index; zero
// disables deliberate failures. Start preserves the three-device walkthrough.
type Options struct {
	Devices, FaultDevice int
	DataSources          bool
	Vendors              bool
}

func (o Options) Validate() error {
	if o.Devices < 1 || o.Devices > 1000 {
		return fmt.Errorf("demo devices must be between 1 and 1000")
	}
	if o.FaultDevice < 0 || o.FaultDevice > o.Devices {
		return fmt.Errorf("demo fault-device must be zero or a valid device index")
	}
	return nil
}

type Simulation struct {
	vendors []string
	servers []*http.Server
	workers sync.WaitGroup
	once    sync.Once
}

func (s *Simulation) Close() {
	s.once.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		for _, server := range s.servers {
			_ = server.Shutdown(ctx)
			_ = server.Close()
		}
		s.workers.Wait()
	})
}
func Start(ctx context.Context, reg *registry.Service, devices *device.Service, exec *executor.Executor) (*Simulation, error) {
	return StartWithOptions(ctx, reg, devices, exec, Options{Devices: 3, FaultDevice: 3})
}

func StartWithOptions(ctx context.Context, reg *registry.Service, devices *device.Service, exec *executor.Executor, options Options) (*Simulation, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	files, err := examples.DemoFiles()
	if err != nil {
		return nil, err
	}
	imported, err := reg.ImportSystemFiles(ctx, files)
	if err != nil {
		return nil, err
	}
	_, pkg, err := reg.Active(ctx, imported.Package.Name, imported.Package.Version)
	if err != nil {
		return nil, err
	}
	simulation := &Simulation{}
	for i := 1; i <= options.Devices; i++ {
		if err = simulation.add(ctx, devices, exec, pkg, i, i == options.FaultDevice); err != nil {
			simulation.Close()
			return nil, err
		}
	}
	if options.DataSources {
		if err = simulation.addDataSources(ctx, reg, devices); err != nil {
			simulation.Close()
			return nil, err
		}
	}
	if options.Vendors {
		if err = simulation.addVendors(ctx, reg, devices); err != nil {
			simulation.Close()
			return nil, err
		}
	}
	return simulation, nil
}
func (s *Simulation) add(ctx context.Context, devices *device.Service, exec *executor.Executor, pkg *pkgspec.Package, index int, faulty bool) error {
	password := os.Getenv("SF_DEVICE_SECRET_DEMO_PASSWORD")
	stored := password
	if password == "" {
		var err error
		password, err = auth.RandomSecret()
		if err != nil {
			return err
		}
		stored = password
	} else {
		stored = "env:SF_DEVICE_SECRET_DEMO_PASSWORD"
	}
	fw, err := mock.New(pkg.Catalog.Mock, mock.Options{Credential: password, Seed: 42})
	if err != nil {
		return err
	}
	address, err := s.listen(fw)
	if err != nil {
		return err
	}
	config := map[string]any{"base_url": address, "username": "demo", "tls_verify": true}
	if err = seed(ctx, exec, pkg, config, password); err != nil {
		return err
	}
	zone := "boundary"
	if index == 2 {
		zone = "internal"
	}
	input := device.WriteInput{Name: fmt.Sprintf("secfabric 防火墙 %d（模拟）", index), PackageName: pkg.Metadata.Name, PackageVersion: pkg.Metadata.Version, Labels: map[string]string{"zone": zone, "site": fmt.Sprintf("demo-%d", index), "secfabric.demo": "true", "secfabric.demo.key": fmt.Sprintf("demo-fw-%d", index)}, Config: config, Secrets: map[string]any{"password": stored}}
	if err = devices.InitializeDemo(ctx, input); err != nil {
		return err
	}
	if faulty {
		return fw.SetFault("disconnect")
	}
	return nil
}
func seed(ctx context.Context, exec *executor.Executor, pkg *pkgspec.Package, config map[string]any, password string) error {
	id := "demo-seed:" + uuid.NewString()
	defer exec.Forget(id)
	d := executor.Device{ID: id, PackageRef: pkg, Config: config, Secret: map[string]any{"password": password}}
	for _, ip := range []string{"192.0.2.42", "198.51.100.0/24", "2001:db8::42"} {
		if _, err := exec.Invoke(ctx, d, "blocklist.add", map[string]any{"ip": ip, "comment": "Demo entry"}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Simulation) listen(handler http.Handler) (string, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	s.servers = append(s.servers, server)
	s.workers.Add(1)
	go func() { defer s.workers.Done(); _ = server.Serve(listener) }()
	return "http://" + listener.Addr().String(), nil
}
