package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	intl "github.com/waterkyuu/go-intl"
)

// TestNamespaceExtract selects descendants at a dotted boundary without stripping the prefix twice.
func TestNamespaceExtract(t *testing.T) {
	dir := t.TempDir()
	file := putFixture(t, dir, "messages.go", `package messages
import "github.com/waterkyuu/go-intl"
var _ = intl.Define("en", map[string]string{
    "auth": "Root message", "auth.title": "Sign in", "auth.auth.title": "Repeated",
    "auth.errors.invalid": "Invalid", "author.title": "Author", "common.title": "Common",
})
`)
	for namespace, want := range map[string]map[string]string{
		"auth":        {"title": "Sign in", "auth.title": "Repeated", "errors.invalid": "Invalid"},
		"auth.errors": {"invalid": "Invalid"},
	} {
		t.Run(namespace, func(t *testing.T) {
			var out bytes.Buffer
			if err := run(
				[]string{"extract", "-layout", "namespaces", "-namespace", namespace, file},
				&out,
			); err != nil {
				t.Fatal(err)
			}
			var got map[string]string
			if err := json.Unmarshal(out.Bytes(), &got); err != nil || !maps.Equal(got, want) {
				t.Fatalf("got %v, %v; want %v", got, err, want)
			}
		})
	}
	var defaultOutput, explicitOutput bytes.Buffer
	if err := run([]string{"extract", file}, &defaultOutput); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"extract", "-layout", "files", file}, &explicitOutput); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(defaultOutput.Bytes(), explicitOutput.Bytes()) {
		t.Fatal("explicit files layout changed extraction")
	}
}

// TestNamespaceExtractErrors rejects invalid scopes and validates the whole locale before selecting keys.
func TestNamespaceExtractErrors(t *testing.T) {
	for name, definition := range map[string]string{
		"root only":    `map[string]string{"auth": "Root", "author.title": "Other"}`,
		"invalid ICU":  `map[string]string{"auth.title": "Sign in", "other.title": "{broken"}`,
		"duplicate":    `map[string]string{"auth.title": "A", "auth.title": "B"}`,
		"no namespace": `map[string]string{"AUTH.title": "Different case"}`,
	} {
		t.Run(name, func(t *testing.T) {
			file := putFixture(t, t.TempDir(), "messages.go", "package messages\n"+
				`import "github.com/waterkyuu/go-intl"`+"\nvar _ = intl.Define(\"en\", "+definition+")\n")
			var out bytes.Buffer
			if err := run(
				[]string{"extract", "-layout", "namespaces", "-namespace", "auth", file},
				&out,
			); err == nil ||
				out.Len() != 0 {
				t.Fatalf("invalid extraction returned %v and %q", err, out.String())
			}
		})
	}
	for _, namespace := range []string{"", ".auth", "auth.", "auth..errors", "auth. .errors", "auth/errors", `auth\errors`, "auth*"} {
		var out bytes.Buffer
		if err := run(
			[]string{"extract", "-layout", "namespaces", "-namespace", namespace},
			&out,
		); err == nil ||
			out.Len() != 0 {
			t.Fatalf("accepted namespace %q: %v, %q", namespace, err, out.String())
		}
	}
	for _, command := range []string{"extract", "check", "merge", "compile"} {
		var out bytes.Buffer
		if err := run([]string{command, "-layout", "unknown", "-h"}, &out); err != nil {
			t.Fatalf("%s help failed: %v", command, err)
		}
		out.Reset()
		args := []string{command, "-layout", "unknown"}
		if command == "compile" {
			args = append(args, "-default", "en")
		}
		if err := run(args, &out); err == nil || out.Len() != 0 {
			t.Fatalf("%s accepted an unknown layout: %v", command, err)
		}
	}
	var out bytes.Buffer
	if err := run([]string{"extract", "-namespace", "auth"}, &out); err == nil || out.Len() != 0 {
		t.Fatalf("files layout accepted -namespace: %v", err)
	}
}

// TestNamespaceCatalogCommands covers every input format and verifies merged output reloads without double prefixes.
func TestNamespaceCatalogCommands(t *testing.T) {
	for extension, document := range map[string]string{
		"json": `{"title":"Connexion","empty":"","extra":"Extra"}`,
		"yaml": "title: Connexion\nempty: ''\nextra: Extra\n",
		"yml":  "title: Connexion\nempty: ''\nextra: Extra\n",
		"toml": "title = 'Connexion'\nempty = ''\nextra = 'Extra'\n",
		"csv":  "key,message\ntitle,Connexion\nempty,\nextra,Extra\n",
	} {
		t.Run(extension, func(t *testing.T) {
			dir := t.TempDir()
			base := putFixture(
				t,
				dir,
				"en/auth.errors.json",
				`{"title":"Sign in","form":{"submit":"Submit"},"empty":"Default"}`,
			)
			target := putFixture(t, dir, "fr/auth.errors."+extension, document)
			extra := putFixture(t, dir, "extra/fr/auth.errors.json", `{"form.submit":"Envoyer"}`)
			common := putFixture(t, dir, "fr/common.json", `{"form.submit":"Unrelated"}`)
			var out bytes.Buffer
			if err := run(
				[]string{"check", "-layout", "namespaces", "-base", base, target, common},
				&out,
			); err == nil || !strings.Contains(err.Error(), "auth.errors.form.submit") ||
				out.Len() != 0 {
				t.Fatalf("other namespace hid missing key: %v, %q", err, out.String())
			}
			if err := run(
				[]string{"check", "-layout", "namespaces", "-base", base, target, extra, common, target, extra},
				&out,
			); err != nil {
				t.Fatalf("split locale check failed: %v", err)
			}
			if err := run([]string{"merge", "-layout", "namespaces", "-base", base, target}, &out); err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"title": "Connexion", "form.submit": "Submit", "empty": "", "extra": "Extra"}
			var got map[string]string
			if err := json.Unmarshal(out.Bytes(), &got); err != nil || !maps.Equal(got, want) {
				t.Fatalf("merged %v, %v; want %v", got, err, want)
			}
			merged := putFixture(t, dir, "merged/fr/auth.errors.json", out.String())
			out.Reset()
			if err := run([]string{"check", "-layout", "namespaces", "-base", base, merged}, &out); err != nil {
				t.Fatalf("merged JSON cannot be checked: %v", err)
			}
			sources, err := intl.LoadNamespacesFS(os.DirFS(filepath.Join(dir, "merged")), "fr/auth.errors.json")
			if err != nil {
				t.Fatal(err)
			}
			catalog, err := intl.New("fr", sources...)
			if err != nil {
				t.Fatal(err)
			}
			if text := catalog.Translations("fr", "auth.errors")("form.submit"); text != "Submit" {
				t.Fatalf("merged namespace rendered %q", text)
			}
		})
	}
}

// TestNamespaceCatalogFailures rejects incompatible namespaces, malformed data and single-file globs before output.
func TestNamespaceCatalogFailures(t *testing.T) {
	dir := t.TempDir()
	base := putFixture(t, dir, "en/auth.json", `{"title":"Sign in"}`)
	for _, filename := range []string{"fr/common.json", "fr/Auth.json"} {
		target := putFixture(t, dir, filename, `{"title":"Other"}`)
		var out bytes.Buffer
		if err := run(
			[]string{"merge", "-layout", "namespaces", "-base", base, target},
			&out,
		); err == nil || !strings.Contains(err.Error(), "matching") ||
			out.Len() != 0 {
			t.Fatalf("merged different namespaces: %v, %q", err, out.String())
		}
	}
	broken := putFixture(t, dir, "fr/auth.json", `{"title":"{broken"}`)
	invalid := putFixture(t, dir, "invalid%tag/auth.json", `{}`)
	for _, command := range []string{"check", "merge"} {
		for _, target := range []string{broken, invalid, filepath.Join(dir, "fr", "*.json"), filepath.Join(dir, "*", "auth.json")} {
			var out bytes.Buffer
			if err := run(
				[]string{command, "-layout", "namespaces", "-base", base, target},
				&out,
			); err == nil ||
				out.Len() != 0 {
				t.Fatalf("%s accepted %q: %v, %q", command, target, err, out.String())
			}
		}
	}
	emptyBase := putFixture(t, dir, "en/empty.json", `{}`)
	emptyTarget := putFixture(t, dir, "fr/empty.json", `{}`)
	var out bytes.Buffer
	if err := run(
		[]string{"merge", "-layout", "namespaces", "-base", emptyBase, emptyTarget},
		&out,
	); err != nil ||
		out.String() != "{}\n" {
		t.Fatalf("empty merge returned %v, %q", err, out.String())
	}
}

// TestNamespaceCatalogLogicalPaths derives languages from the supplied path even through symlinks.
func TestNamespaceCatalogLogicalPaths(t *testing.T) {
	dir := t.TempDir()
	base := putFixture(t, dir, "en/fr.json", `{"title":"Title"}`)
	shared := putFixture(t, dir, "shared.json", `{"title":"Titre"}`)
	link := filepath.Join(dir, "fr", "fr.json")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(shared, link); err != nil {
		t.Skipf("cannot create source symlink: %v", err)
	}
	source, err := readCatalog(link, "namespaces")
	if err != nil || source.Locale() != "fr" || source.Messages()["fr.title"] != "Titre" {
		t.Fatalf("logical namespace path changed: %v, %v", source, err)
	}
	var out bytes.Buffer
	if err := run([]string{"check", "-layout", "namespaces", "-base", base, link}, &out); err != nil {
		t.Fatal(err)
	}
}

// TestNamespaceCatalogRelativePaths resolves bare filenames inside locale directories without resolving symlinks.
func TestNamespaceCatalogRelativePaths(t *testing.T) {
	dir := t.TempDir()
	putFixture(t, dir, "en/auth.json", `{"title":"Sign in"}`)
	putFixture(t, dir, "fr/auth.json", `{"title":"Connexion"}`)
	for _, locale := range []string{"en", "fr"} {
		t.Run(locale, func(t *testing.T) {
			t.Chdir(filepath.Join(dir, locale))
			for _, name := range []string{"auth.json", "./auth.json"} {
				base := filepath.Join("..", "en", "auth.json")
				target := filepath.Join("..", "fr", "auth.json")
				if locale == "en" {
					base = name
				} else {
					target = name
				}
				for _, command := range []string{"check", "merge"} {
					var out bytes.Buffer
					if err := run([]string{command, "-layout", "namespaces", "-base", base, target}, &out); err != nil {
						t.Fatalf("%s with relative locale paths: %v", command, err)
					}
				}
			}
		})
	}
}
