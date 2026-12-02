package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

func copyReference(source, destination string) error {
	return walkReference(source, func(path, relative string, info fs.FileInfo) error {
		target := filepath.Join(destination, relative)
		if info.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		defer input.Close()
		output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm()|0600)
		if err != nil {
			return err
		}
		_, err = io.Copy(output, input)
		closeErr := output.Close()
		if err != nil {
			return err
		}
		return closeErr
	})
}

func walkReference(source string, visit func(string, string, fs.FileInfo) error) error {
	return filepath.Walk(source, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if info.IsDir() && (info.Name() == ".git" || info.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if info.Name() == ".env" {
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("reference symlink is not allowed: %s", relative)
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("reference contains special file: %s", relative)
		}
		return visit(path, relative, info)
	})
}

func referenceDigest(source string) (string, error) {
	h := sha256.New()
	err := walkReference(source, func(path, relative string, info fs.FileInfo) error {
		_, _ = fmt.Fprintf(h, "%s\x00%s\x00", relative, info.Mode())
		if info.IsDir() {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		_, err = io.Copy(h, file)
		return err
	})
	return hex.EncodeToString(h.Sum(nil)), err
}

func buildReference(ctx context.Context, source, work string) (string, error) {
	copyPath := filepath.Join(work, "reference")
	if err := copyReference(source, copyPath); err != nil {
		return "", err
	}
	binary := filepath.Join(work, "octobus")
	command := referenceCommand(ctx, "build", "-o", binary, "./cmd/octobus")
	command.Dir = copyPath
	output, err := command.CombinedOutput()
	if writeErr := os.WriteFile(filepath.Join(work, "build.log"), output, 0600); writeErr != nil {
		return "", writeErr
	}
	if err != nil {
		return "", fmt.Errorf("reference build failed: %s", strings.TrimSpace(string(output)))
	}
	return binary, nil
}

// The reference may require a newer compiler; this override is confined to its
// temporary checkout and never changes the secfabric process environment.
func referenceCommand(ctx context.Context, args ...string) *exec.Cmd {
	compiler := os.Getenv("OCTOBUS_GO")
	if compiler == "" {
		compiler = "go"
	}
	command := exec.CommandContext(ctx, compiler, args...)
	command.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off")
	if root := os.Getenv("OCTOBUS_GOROOT"); root != "" {
		command.Env = append(command.Env, "GOROOT="+root)
	}
	return command
}

type gateway struct {
	sequence              uint64
	binary, work, address string
	command               *exec.Cmd
	log                   *safeLog
	done                  chan error
}

func startGateway(ctx context.Context, binary, work string, cases []Case) (*gateway, error) {
	command, err := isolatedReferenceCommand(ctx, binary)
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		return nil, err
	}
	log, err := newSafeLog(filepath.Join(work, "gateway.log"), cases)
	if err != nil {
		return nil, err
	}
	g := &gateway{binary: binary, work: work, address: address, log: log, done: make(chan error, 1)}
	g.command = command
	g.command.Args = append(g.command.Args, "--addr", address, "serve", "--data-dir", filepath.Join(work, "state"), "--runtime-hardening", "off")
	g.command.Dir = work
	g.command.Env = referenceRuntimeEnvironment("OCTOBUS_BOOTSTRAP_ADMIN_TOKEN=fake-parity-admin-token")
	g.command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	g.command.Stdout = log
	g.command.Stderr = log
	if err := g.command.Start(); err != nil {
		_ = log.Close()
		return nil, err
	}
	go func() { g.done <- g.command.Wait() }()
	for range 100 {
		connection, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err == nil {
			_ = connection.Close()
			return g, nil
		}
		select {
		case <-g.done:
			_ = syscall.Kill(-g.command.Process.Pid, syscall.SIGKILL)
			_ = log.Close()
			return nil, fmt.Errorf("isolated reference gateway exited before readiness (see gateway log)")
		case <-ctx.Done():
			g.close()
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	g.close()
	return nil, fmt.Errorf("reference gateway did not listen on its allocated loopback port")
}

func (g *gateway) close() {
	// The gateway owns this process group; no existing user process is targeted.
	_ = syscall.Kill(-g.command.Process.Pid, syscall.SIGTERM)
	select {
	case <-g.done:
	case <-time.After(3 * time.Second):
		_ = syscall.Kill(-g.command.Process.Pid, syscall.SIGKILL)
		<-g.done
	}
	_ = g.log.Close()
}

func (g *gateway) cli(ctx context.Context, args ...string) error {
	command, err := isolatedReferenceCommand(ctx, g.binary, append([]string{"--addr", g.address}, args...)...)
	if err != nil {
		return err
	}
	command.Dir = g.work
	command.Env = referenceRuntimeEnvironment("OCTOBUS_ADMIN_TOKEN=fake-parity-admin-token")
	output, err := command.CombinedOutput()
	_, _ = g.log.Write(output)
	if err != nil {
		return fmt.Errorf("reference CLI %s failed (see gateway log)", args[0])
	}
	return nil
}

var referenceIDUnsafe = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

// referenceServiceID maps a reference service directory to the reference CLI's
// identifier contract (^[a-zA-Z][a-zA-Z0-9_-]{0,62}$). Names that already fit
// keep their readable form; others are sanitized and suffixed with a short
// digest of the original directory so distinct services cannot collide.
func referenceServiceID(directory string) string {
	id := "parity-" + directory
	if !referenceIDUnsafe.MatchString(id) && len(id) <= 63 {
		return id
	}
	sum := sha256.Sum256([]byte(directory))
	suffix := "-" + hex.EncodeToString(sum[:])[:10]
	id = referenceIDUnsafe.ReplaceAllString(id, "-")
	if len(id) > 63-len(suffix) {
		id = id[:63-len(suffix)]
	}
	return id + suffix
}

func (g *gateway) instanceName(_ string, index int) string {
	g.sequence++
	return fmt.Sprintf("parity-case-%d-%d", index, g.sequence)
}
