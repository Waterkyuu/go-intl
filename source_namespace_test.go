package intl

import (
	"errors"
	"io/fs"
	"maps"
	"strings"
	"testing"
	"testing/fstest"
)

// TestLoadNamespacesFSFormats checks relative keys, nested objects and empty messages in every format.
func TestLoadNamespacesFSFormats(t *testing.T) {
	documents := map[string]string{
		"json": "\ufeff" + `{"title":"Sign in","form":{"submit":"Submit"},"empty":""}`,
		"toml": "title = 'Sign in'\nempty = ''\n[form]\nsubmit = 'Submit'\n",
		"yaml": "title: Sign in\nform:\n  submit: Submit\nempty: ''\n",
		"yml":  "title: Sign in\nform.submit: Submit\nempty: ''\n",
		"csv":  "key,message\ntitle,Sign in\nform.submit,Submit\nempty,\n",
	}
	want := map[string]string{
		"auth.title":       "Sign in",
		"auth.form.submit": "Submit",
		"auth.empty":       "",
	}
	for extension, document := range documents {
		t.Run(extension, func(t *testing.T) {
			name := "locales/zh-Hant-TW/auth." + extension
			files := fstest.MapFS{name: &fstest.MapFile{Data: []byte(document)}}
			sources, err := LoadNamespacesFS(files, "locales/*/*", name)
			if err != nil {
				t.Fatal(err)
			}
			if len(sources) != 1 {
				t.Fatalf("got %d sources, want one", len(sources))
			}
			source := sources[0]
			matchesOrigin := source.origin == name && source.Locale() == "zh-Hant-TW"
			if !matchesOrigin || !maps.Equal(source.Messages(), want) {
				t.Fatalf("got %+v, want %s, zh-Hant-TW, %v", source, name, want)
			}
			catalog, err := New("zh-Hant-TW", sources...)
			if err != nil {
				t.Fatal(err)
			}
			if got := catalog.Translations("zh-Hant-TW", "auth")("form.submit"); got != "Submit" {
				t.Fatalf("got %q, want Submit", got)
			}
		})
	}
}

// TestLoadNamespacesFSFallback verifies independent namespaces and fallback after split loading.
func TestLoadNamespacesFSFallback(t *testing.T) {
	files := fstest.MapFS{
		"locales/en/auth.json": &fstest.MapFile{Data: []byte(`{
			"title": "Sign in",
			"form": {"submit": "Submit"},
			"empty": "Default",
			"items": "{n, plural, one {# item} other {# items}}"
		}`)},
		"locales/en/common.json":  &fstest.MapFile{Data: []byte(`{"title":"Common"}`)},
		"locales/fr/auth.json":    &fstest.MapFile{Data: []byte(`{"title":"Connexion","empty":""}`)},
		"locales/fr-CA/auth.json": &fstest.MapFile{Data: []byte(`{"regional":"Québec"}`)},
	}
	sources, err := LoadNamespacesFS(files, "locales/*/*.json")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := New("en", sources...)
	if err != nil {
		t.Fatal(err)
	}
	locale := catalog.Locale("fr-CA")
	auth := locale.Translations("auth")
	cases := []struct {
		// name identifies the lookup contract.
		name string
		// got is rendered through the public catalog API.
		got string
		// want is the expected translation or qualified missing key.
		want string
	}{
		{name: "selected language", got: auth("regional"), want: "Québec"},
		{name: "parent language", got: auth("title"), want: "Connexion"},
		{name: "default language", got: auth("form.submit"), want: "Submit"},
		{name: "empty translation", got: auth("empty"), want: ""},
		{name: "missing namespace", got: locale.Translations("common")("title"), want: "Common"},
		{name: "nested scope", got: locale.Scope("auth").Scope("form").Text("submit"), want: "Submit"},
		{name: "full key", got: locale.Text("auth.title"), want: "Connexion"},
		{name: "missing key", got: auth("unknown"), want: "auth.unknown"},
		{name: "message language plural", got: auth("items", Values{"n": 0}), want: "0 items"},
		{name: "unsupported language", got: catalog.Translations("de", "auth")("title"), want: "Sign in"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
	if _, err := locale.Scope("auth").Format("unknown"); !errors.Is(err, ErrMissingMessage) {
		t.Fatalf("missing key lost its cause: %v", err)
	}
}

// TestLoadNamespacesFSLayouts ensures layout selection never depends on guessing language-like names.
func TestLoadNamespacesFSLayouts(t *testing.T) {
	files := fstest.MapFS{
		"locales/en/fr.json":          &fstest.MapFile{Data: []byte(`{"title":"Title"}`)},
		"locales/en/auth.errors.json": &fstest.MapFile{Data: []byte(`{"invalid":"Invalid password"}`)},
	}
	legacy, err := LoadFS(files, "locales/en/fr.json")
	if err != nil {
		t.Fatal(err)
	}
	if legacy[0].Locale() != "fr" || !maps.Equal(legacy[0].Messages(), map[string]string{"title": "Title"}) {
		t.Fatalf("legacy layout changed: %+v", legacy)
	}
	sources, err := LoadNamespacesFS(files, "locales/en/*.json")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := New("en", sources...)
	if err != nil {
		t.Fatal(err)
	}
	if got := catalog.Translations("en", "fr")("title"); got != "Title" {
		t.Fatalf("language-like namespace rendered %q", got)
	}
	if got := catalog.Translations("en", "auth", "errors")("invalid"); got != "Invalid password" {
		t.Fatalf("dotted namespace rendered %q", got)
	}
}

// TestLoadNamespacesFSInvalidDocuments requires file diagnostics and no partial sources on failure.
func TestLoadNamespacesFSInvalidDocuments(t *testing.T) {
	cases := []struct {
		// name identifies the invalid layout or document.
		name string
		// path is the resource path used by the loader.
		path string
		// document is the file content to decode.
		document string
		// diagnostic is the expected reason for rejecting the resource.
		diagnostic string
	}{
		{name: "missing locale directory", path: "auth.json", document: `{}`, diagnostic: "parse locale"},
		{name: "invalid locale", path: "locales/invalid%tag/auth.json", document: `{}`, diagnostic: "parse locale"},
		{name: "empty namespace", path: "en/.json", document: `{}`, diagnostic: "invalid namespace"},
		{
			name:       "empty namespace segment",
			path:       "en/auth..errors.json",
			document:   `{}`,
			diagnostic: "invalid namespace",
		},
		{name: "blank namespace segment", path: "en/auth. .json", document: `{}`, diagnostic: "invalid namespace"},
		{
			name:       "duplicate JSON key",
			path:       "en/auth.json",
			document:   `{"title":"A","title":"B"}`,
			diagnostic: "duplicate JSON key",
		},
		{
			name:       "flattened collision",
			path:       "en/auth.json",
			document:   `{"form":{"title":"A"},"form.title":"B"}`,
			diagnostic: "duplicate message key",
		},
		{
			name:       "invalid relative key",
			path:       "en/auth.json",
			document:   `{"form..title":"A"}`,
			diagnostic: "invalid message key",
		},
		{name: "invalid JSON", path: "en/auth.json", document: `{"title":`, diagnostic: "EOF"},
		{name: "invalid TOML", path: "en/auth.toml", document: "title = 3", diagnostic: "must be a string"},
		{name: "invalid YAML", path: "en/auth.yaml", document: "title: true", diagnostic: "must be a string"},
		{name: "invalid CSV", path: "en/auth.csv", document: "id,text\ntitle,Sign in\n", diagnostic: "header"},
		{name: "unsupported format", path: "en/auth.txt", document: `{}`, diagnostic: "unsupported catalog extension"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{
				"en/valid.json": &fstest.MapFile{Data: []byte(`{"title":"Valid"}`)},
				tc.path:         &fstest.MapFile{Data: []byte(tc.document)},
			}
			sources, err := LoadNamespacesFS(files, "en/valid.json", tc.path)
			if sources != nil || err == nil {
				t.Fatalf("got %v, %v; want no sources and an error", sources, err)
			}
			if !strings.Contains(err.Error(), tc.path) || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("got %v, %v; want no sources and %s error for %s", sources, err, tc.diagnostic, tc.path)
			}
		})
	}
}

// TestLoadNamespacesFSGlobs checks glob validation, ordering, deduplication and directory errors.
func TestLoadNamespacesFSGlobs(t *testing.T) {
	files := fstest.MapFS{
		"locales/en/auth.json":   &fstest.MapFile{Data: []byte(`{}`)},
		"locales/en/common.json": &fstest.MapFile{Data: []byte(`{}`)},
	}
	sources, err := LoadNamespacesFS(files, "locales/en/*.json", "locales/en/auth.json")
	if err != nil || len(sources) != 2 {
		t.Fatalf("got %v, %v; want two sources", sources, err)
	}
	if sources[0].origin != "locales/en/auth.json" || sources[1].origin != "locales/en/common.json" {
		t.Fatalf("unexpected source order: %v", sources)
	}
	if sources, err := LoadNamespacesFS(files, "locales/*/*.yaml"); sources != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v, %v; want no sources and missing match", sources, err)
	}
	if _, err := LoadNamespacesFS(files, "["); err == nil {
		t.Fatal("expected invalid glob error")
	}
	if _, err := LoadNamespacesFS(files); err == nil {
		t.Fatal("expected missing pattern error")
	}
	if _, err := LoadNamespacesFS(nil, "*"); err == nil {
		t.Fatal("expected nil filesystem error")
	}
	sources, err = LoadNamespacesFS(files, "locales/*")
	if sources != nil || err == nil {
		t.Fatalf("got %v, %v; want no sources and an error", sources, err)
	}
	if !strings.Contains(err.Error(), "locales/en") {
		t.Fatalf("got %v, %v; want a file-specific directory error", sources, err)
	}
}

// TestLoadNamespacesFSConstruction keeps conflicts and ICU validation at catalog construction.
func TestLoadNamespacesFSConstruction(t *testing.T) {
	files := fstest.MapFS{
		"en/auth.json":   &fstest.MapFile{Data: []byte(`{"title":"Sign in"}`)},
		"en/auth.yaml":   &fstest.MapFile{Data: []byte("title: Sign in\n")},
		"en/broken.json": &fstest.MapFile{Data: []byte(`{"title":"{n, plural, one {item}}"}`)},
	}
	for _, pattern := range []string{"en/auth.*", "en/broken.json"} {
		t.Run(pattern, func(t *testing.T) {
			sources, err := LoadNamespacesFS(files, pattern)
			if err != nil {
				t.Fatal(err)
			}
			catalog, err := New("en", sources...)
			if catalog != nil || err == nil {
				t.Fatalf("got %v, %v; want no catalog and an error", catalog, err)
			}
			if !strings.Contains(err.Error(), "en/") || !strings.Contains(err.Error(), ".title") {
				t.Fatalf("got %v, %v; want source-specific compilation error", catalog, err)
			}
		})
	}
	sources, err := LoadNamespacesFS(files, "en/auth.json")
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := LoadFS(fstest.MapFS{
		"en.json": &fstest.MapFile{Data: []byte(`{"common":{"title":"Common"}}`)},
	}, "en.json")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := New("en", append(sources, legacy...)...)
	if err != nil {
		t.Fatal(err)
	}
	if got := catalog.Translations("en", "common")("title"); got != "Common" {
		t.Fatalf("mixed layout rendered %q", got)
	}
	_, err = New("en", append(sources, Define("en", map[string]string{"auth.title": "Sign in"}))...)
	if err == nil || !strings.Contains(err.Error(), "duplicate key") {
		t.Fatalf("expected duplicate key across source types, got %v", err)
	}
}
