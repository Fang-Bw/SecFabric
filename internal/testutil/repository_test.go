package testutil

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestRepositoryContainsNoPrivateKeys(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	// Include untracked, nonignored additions so this gate also protects work
	// awaiting review. Deleted tracked paths need not exist in the working tree.
	paths, err := exec.Command("git", "-C", root, "ls-files", "--cached", "--others", "--exclude-standard", "-z").Output()
	if err != nil {
		t.Fatalf("list repository files: %v", err)
	}
	marker := regexp.MustCompile(`BEGIN (RSA |EC |OPENSSH |ENCRYPTED )?PRIVATE KEY`)
	for _, path := range bytes.Split(paths, []byte{0}) {
		name := string(path)
		if name == "" || excludedRepositoryPath(name) {
			continue
		}
		scanRepositoryPrivateKey(t, root, name, marker)
	}
}

func excludedRepositoryPath(name string) bool {
	for _, part := range strings.Split(filepath.ToSlash(name), "/") {
		if part == "node_modules" || part == ".cache" {
			return true
		}
	}
	return false
}

func scanRepositoryPrivateKey(t *testing.T, root, name string, marker *regexp.Regexp) {
	t.Helper()
	path := filepath.Join(root, name)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		t.Fatalf("stat %s: %v", name, err)
	}
	if !info.Mode().IsRegular() {
		return // A checked-in symlink stores a path, not its target's contents.
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	if marker.Match(data) {
		t.Errorf("private key material in repository file %s; generate test keys at runtime", name)
	}
}
