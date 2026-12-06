package tls_test

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatalf("repo root: %v", err)
	}
	return string(root[:len(root)-1])
}

func TestMigrationScenarios(t *testing.T) {
	if _, err := exec.LookPath("openssl"); err != nil {
		t.Skip("openssl unavailable")
	}
	root := repoRoot(t)
	cmd := exec.Command("bash", filepath.Join(root, "tests", "tls", "migration-scenarios.sh"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("migration scenarios failed: %v\n%s", err, out)
	}
}
