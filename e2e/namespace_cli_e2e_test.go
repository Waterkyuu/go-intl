package e2e_test

import (
	"os"
	"path/filepath"
	"testing"

	intl "github.com/waterkyuu/go-intl"
)

// TestNamespaceCLI closes the native extraction, namespace checking, merging and runtime translation loop.
func TestNamespaceCLI(t *testing.T) {
	env := newAOTEnvironment(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "messages.go")
	putFixture(t, dir, "messages.go", `package messages
import "github.com/waterkyuu/go-intl"
var _ = intl.Define("en", map[string]string{
    "auth.title": "Sign in", "auth.hello": "Hello, {name}!", "common.title": "Common",
})
`)
	base := filepath.Join(dir, "locales", "en", "auth.json")
	extracted := env.runCLI(t, []string{"extract", "-layout", "namespaces", "-namespace", "auth", source})
	putFixture(t, dir, "locales/en/auth.json", string(extracted))
	target := filepath.Join(dir, "locales", "fr", "auth.json")
	putFixture(t, dir, "locales/fr/auth.json", `{"title":"Connexion"}`)
	merged := env.runCLI(t, []string{"merge", "-layout", "namespaces", "-base", base, target})
	putFixture(t, dir, "merged/fr/auth.json", string(merged))
	env.runCLI(
		t,
		[]string{"check", "-layout", "namespaces", "-base", base, filepath.Join(dir, "merged", "fr", "auth.json")},
	)
	sources, err := intl.LoadNamespacesFS(os.DirFS(dir), "locales/en/auth.json", "merged/fr/auth.json")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := intl.New("en", sources...)
	if err != nil {
		t.Fatal(err)
	}
	translate := catalog.Translations("fr", "auth")
	if got := translate("title"); got != "Connexion" {
		t.Fatalf("existing translation changed: %q", got)
	}
	if got := translate("hello", intl.Values{"name": "Ada"}); got != "Hello, Ada!" {
		t.Fatalf("merged translation cannot render: %q", got)
	}
	if catalog.Locale("en").Has("common.title") || catalog.Locale("fr").Has("auth.auth.title") {
		t.Fatal("namespace extraction or merging changed the key scope")
	}
}
