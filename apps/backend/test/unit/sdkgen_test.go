package unit_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	authsvc "github.com/arbeiter/auth-platform/internal/auth"
	"github.com/arbeiter/auth-platform/internal/sdkgen"
)

const repositoryRoot = "../../../.."

func TestSDKsMatchTheAPI(t *testing.T) {
	stale, err := sdkgen.Stale(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range stale {
		t.Errorf("%s is out of date; run `go run ./cmd/sdkgen` in apps/backend", file.Path)
	}
}

func TestSDKGeneratorRestoresDriftAndKeepsHandWrittenCode(t *testing.T) {
	root := t.TempDir()
	const rust = "sdk/rs/src/lib.rs"
	for _, name := range sdkgen.Paths() {
		content, err := os.ReadFile(filepath.Join(repositoryRoot, name))
		if err != nil {
			t.Fatal(err)
		}
		copied := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(copied), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(copied, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, rust)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Windows checkouts use CRLF, which must survive.
	original = bytes.ReplaceAll(bytes.ReplaceAll(original, []byte("\r\n"), []byte("\n")), []byte("\n"), []byte("\r\n"))
	drifted := bytes.Replace(original, []byte("pub fn transfer_organization("), []byte("pub fn renamed("), 1)
	if err := os.WriteFile(path, drifted, 0o644); err != nil {
		t.Fatal(err)
	}
	stale, err := sdkgen.Stale(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(stale) != 1 || stale[0].Path != rust || !bytes.Equal(stale[0].Content, original) {
		t.Fatalf("expected only %s to be restored, got %d files", rust, len(stale))
	}
}

func TestEveryEndpointIsDescribedForSDKs(t *testing.T) {
	for _, endpoint := range authsvc.Endpoints() {
		if !strings.HasPrefix(endpoint.Path, "/v1/") || endpoint.Name == "" || !strings.HasSuffix(endpoint.Doc, ".") {
			t.Errorf("%s %s needs an SDK name and a one-sentence description", endpoint.Method, endpoint.Path)
		}
	}
}
