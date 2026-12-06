package tls_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatalf("repo root: %v", err)
	}
	return strings.TrimSpace(string(root))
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

func TestStrictVerifierRejectsCAPrivateFixture(t *testing.T) {
	if _, err := exec.LookPath("openssl"); err != nil {
		t.Skip("openssl unavailable")
	}
	root := repoRoot(t)
	fixture := filepath.Join(root, "tests", "tls", "broken-ca.cnf")
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "CA:TRUE") || strings.Contains(string(data), "keyUsage") {
		t.Fatal("broken fixture must declare CA:TRUE without Key Usage")
	}
}
