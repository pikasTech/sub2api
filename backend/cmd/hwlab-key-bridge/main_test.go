package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestProjectedDatabaseSourceMatchesNativeSource(t *testing.T) {
	dir := t.TempDir()
	fields := map[string]string{"DATABASE_HOST": "127.0.0.1", "DATABASE_PORT": "55432", "DATABASE_USER": "native", "DATABASE_PASSWORD": "value=with=equals", "DATABASE_DBNAME": "sub2api", "DATABASE_SSLMODE": "disable"}
	var native string
	for key, value := range fields {
		if err := os.WriteFile(filepath.Join(dir, key), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
		native += key + "=" + value + "\n"
	}
	file := filepath.Join(t.TempDir(), "source.env")
	if err := os.WriteFile(file, []byte(native), 0600); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{file, dir} {
		got, err := readEnv(source)
		if err != nil {
			t.Fatal(err)
		}
		for key, value := range fields {
			if got[key] != value {
				t.Fatalf("source field %s differs", key)
			}
		}
	}
	if err := os.Remove(filepath.Join(dir, "DATABASE_PASSWORD")); err != nil {
		t.Fatal(err)
	}
	if _, err := readEnv(dir); err == nil {
		t.Fatal("missing projected secret must fail")
	}
}

func TestClaudeRouteRequiresAnthropicGroupWithoutActiveFallback(t *testing.T) {
	fallback := int64(42)
	for _, test := range []struct {
		name    string
		backend string
		group   service.Group
		allowed bool
	}{
		{"anthropic", "claude-code-sdk", service.Group{Status: service.StatusActive, Platform: service.PlatformAnthropic}, true},
		{"wrong protocol", "claude-code-sdk", service.Group{Status: service.StatusActive, Platform: service.PlatformOpenAI}, false},
		{"invalid request fallback", "claude-code-sdk", service.Group{Status: service.StatusActive, Platform: service.PlatformAnthropic, FallbackGroupIDOnInvalidRequest: &fallback}, false},
		{"client restriction fallback", "claude-code-sdk", service.Group{Status: service.StatusActive, Platform: service.PlatformAnthropic, ClaudeCodeOnly: true, FallbackGroupID: &fallback}, false},
		{"codex composite", "codex-app-server-stdio", service.Group{Status: service.StatusActive, Platform: service.PlatformComposite}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := routeGroupAllowed(test.backend, &test.group); got != test.allowed {
				t.Fatalf("group allowed = %t, want %t", got, test.allowed)
			}
		})
	}
}

func TestEmptyInjectionDoesNotUseDeploymentRoutes(t *testing.T) {
	if _, err := injectedRoutes(nil); err == nil {
		t.Fatal("empty injection must fail closed")
	}
	if _, err := injectedRoutes([]route{}); err == nil {
		t.Fatal("empty route list must fail closed")
	}
	got, err := injectedRoutes([]route{{ID: "mixed", GroupID: 2}})
	if err != nil || len(got) != 1 || got[0].ID != "mixed" {
		t.Fatalf("explicit injection rejected: %#v %v", got, err)
	}
}
