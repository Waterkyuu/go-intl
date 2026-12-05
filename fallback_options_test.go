package intl

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
)

// fallbackSources supplies colliding messages to expose every tier of lookup priority.
func fallbackSources() []Source {
	return []Source{
		Define("en", map[string]string{
			"Menu.local": "English", "Menu.parent": "English", "Menu.rule": "English",
			"Menu.shared": "English", "Menu.last": "Default", "Menu.empty": "English",
			"Menu.invalid": "Valid", "Menu.items": "English",
		}),
		Define("en-GB", map[string]string{"Menu.last": "British default"}),
		Define("fr-CA", map[string]string{"Menu.local": "Canadian", "Menu.invalid": "Hi {name}"}),
		Define("fr", map[string]string{"Menu.parent": "French", "Menu.rule": "French"}),
		Define("de", map[string]string{
			"Menu.rule": "German", "Menu.shared": "German", "Menu.empty": "",
			"Menu.items": "{n, plural, one {# item} other {# items}}",
		}),
		Define("de-CH", map[string]string{"Menu.rule": "Swiss"}),
		Define("it", map[string]string{"Menu.shared": "Italian", "Menu.sharedOnly": "Italian"}),
	}
}

// TestFallbackOrder checks literal rules, shared lists, deduplication and automatic final defaults.
func TestFallbackOrder(t *testing.T) {
	tests := []struct {
		// name identifies the fallback policy being exercised.
		name string
		// selected identifies a loaded locale before fallback starts.
		selected string
		// options supplies the optional initialization configuration.
		options []Option
		// want gives the complete chain, including the selected locale and terminal default.
		want []string
	}{
		{name: "no options", selected: "fr-CA", want: []string{"fr-CA", "fr", "en"}},
		{name: "empty shared", selected: "fr-CA", options: []Option{WithFallbacks()},
			want: []string{"fr-CA", "fr", "en"}},
		{name: "shared", selected: "fr-CA", options: []Option{WithFallbacks("de", "it")},
			want: []string{"fr-CA", "fr", "de", "it", "en"}},
		{name: "literal regional shared", selected: "fr-CA", options: []Option{WithFallbacks("de-CH")},
			want: []string{"fr-CA", "fr", "de-CH", "en"}},
		{name: "locale rule replaces parents", selected: "fr-CA",
			options: []Option{WithLocaleFallbacks(map[string][]string{"FR-ca": {"de-CH", "it"}})},
			want:    []string{"fr-CA", "de-CH", "it", "en"}},
		{name: "empty rule skips parents", selected: "fr-CA",
			options: []Option{WithLocaleFallbacks(map[string][]string{"fr-CA": {}})},
			want:    []string{"fr-CA", "en"}},
		{name: "rule then shared", selected: "fr-CA",
			options: []Option{WithFallbacks("it"), WithLocaleFallbacks(map[string][]string{"fr-CA": {"de"}})},
			want:    []string{"fr-CA", "de", "it", "en"}},
		{name: "unrelated rule", selected: "fr-CA",
			options: []Option{WithLocaleFallbacks(map[string][]string{"de": {"it"}})},
			want:    []string{"fr-CA", "fr", "en"}},
		{name: "rules do not recurse", selected: "fr-CA",
			options: []Option{WithLocaleFallbacks(map[string][]string{"fr-CA": {"de"}, "de": {"fr-CA", "it"}})},
			want:    []string{"fr-CA", "de", "en"}},
		{name: "default moved to end", selected: "fr-CA",
			options: []Option{WithFallbacks("en", "fr", "de", "DE", "fr-CA", "en", "it")},
			want:    []string{"fr-CA", "fr", "de", "it", "en"}},
		{name: "default in rule moved to end", selected: "fr-CA",
			options: []Option{WithLocaleFallbacks(map[string][]string{"fr-CA": {"en", "it", "it", "fr-CA"}})},
			want:    []string{"fr-CA", "it", "en"}},
		{name: "last shared option wins", selected: "fr-CA",
			options: []Option{WithFallbacks("de"), WithFallbacks("it")},
			want:    []string{"fr-CA", "fr", "it", "en"}},
		{name: "last rules option wins", selected: "fr-CA",
			options: []Option{WithLocaleFallbacks(map[string][]string{"fr-CA": {"de"}}), WithLocaleFallbacks(nil)},
			want:    []string{"fr-CA", "fr", "en"}},
		{name: "selected default stays first", selected: "en", options: []Option{WithFallbacks("it", "en")},
			want: []string{"en", "it"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			catalog, err := New("en", fallbackSources(), tc.options...)
			if err != nil {
				t.Fatal(err)
			}
			locale := catalog.Locale(tc.selected)
			got := make([]string, 0, len(locale.chain))
			for _, idx := range locale.chain {
				got = append(got, catalog.locales[idx].tag.String())
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("chain = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestFallbackRendering preserves lookup APIs, empty messages, source rules and formatting errors.
func TestFallbackRendering(t *testing.T) {
	catalog, err := New("en", fallbackSources(),
		WithFallbacks("it"), WithLocaleFallbacks(map[string][]string{"fr-CA": {"de"}}))
	if err != nil {
		t.Fatal(err)
	}
	view := catalog.Locale("fr-CA").Scope("Menu")
	for key, want := range map[string]string{
		"local": "Canadian", "parent": "English", "rule": "German", "shared": "German",
		"last": "Default", "empty": "", "sharedOnly": "Italian", "missing": "Menu.missing",
	} {
		if got := view.Text(key); got != want {
			t.Errorf("Text(%q) = %q, want %q", key, got, want)
		}
	}
	if raw, found := view.Raw("rule"); !found || raw != "German" || !view.Has("empty") || view.Has("missing") {
		t.Fatal("Raw or Has bypassed the configured chain")
	}
	if got := view.Text("items", Values{"n": 0}); got != "0 items" {
		t.Fatalf("fallback used the selected locale's plural rules: %q", got)
	}
	if text, err := view.Format("invalid"); err == nil || text != "" {
		t.Fatalf("formatting failure tried a fallback: %q, %v", text, err)
	}
	if _, err := view.Format("missing"); !errors.Is(err, ErrMissingMessage) {
		t.Fatalf("missing-key identity changed: %v", err)
	}
	if catalog.Translations("fr-CA", "Menu")("rule") != "German" ||
		catalog.Match("fr-CA, it;q=0.5").Scope("Menu").Text("rule") != "German" {
		t.Fatal("translator or request matching bypassed the configured chain")
	}
	if got := catalog.Locale("it").Scope("Menu").Text("shared"); got != "Italian" {
		t.Fatalf("a shared fallback overrode the selected locale: %q", got)
	}
	for _, preference := range []string{"", "@", "ja"} {
		if got := catalog.Locale(preference).Tag().String(); got != "en" {
			t.Errorf("fallback configuration changed negotiation for %q: %s", preference, got)
		}
	}
}

// TestFallbackRegionalDefault keeps a regional default last even when it is an automatic ancestor.
func TestFallbackRegionalDefault(t *testing.T) {
	selectedDefault, err := New("en-GB", fallbackSources(),
		WithLocaleFallbacks(map[string][]string{"en-GB": {}}))
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedDefault.Translations("en-GB", "Menu")("parent"); got != "Menu.parent" {
		t.Fatalf("empty default rule did not skip automatic parents: %q", got)
	}
	for _, options := range [][]Option{{}, {WithFallbacks("en-GB", "de")}} {
		catalog, err := New("en-GB", fallbackSources(), options...)
		if err != nil {
			t.Fatal(err)
		}
		locale := catalog.Locale("fr-CA")
		if last := locale.chain[len(locale.chain)-1]; last != catalog.defaultIndex {
			t.Fatal("regional default was not the final fallback")
		}
		if got := locale.Scope("Menu").Text("last"); got != "Default" {
			t.Fatalf("default parent must be checked before the final default: %q", got)
		}
		if got := catalog.Locale("en-GB").Scope("Menu").Text("last"); got != "British default" {
			t.Fatalf("selected default lost priority: %q", got)
		}
	}
	catalog, err := New("en", []Source{
		Define("en", map[string]string{"title": "Default"}), Define("en-GB", nil),
		Define("de", map[string]string{"title": "German"}),
	}, WithFallbacks("de"))
	if err != nil {
		t.Fatal(err)
	}
	if got := catalog.Translations("en-GB")("title"); got != "German" {
		t.Fatalf("default ancestor was checked before shared fallback: %q", got)
	}
}

// TestFallbackValidation rejects invalid options consistently through every catalog loader.
func TestFallbackValidation(t *testing.T) {
	catalog, err := New("en", fallbackSources())
	if err != nil {
		t.Fatal(err)
	}
	var binary bytes.Buffer
	if err := catalog.WriteCompiled(&binary); err != nil {
		t.Fatal(err)
	}
	loaders := map[string]func(...Option) (*Catalog, error){
		"source": func(options ...Option) (*Catalog, error) { return New("en", fallbackSources(), options...) },
		"Go":     func(options ...Option) (*Catalog, error) { return NewCompiled(catalog.compiledData(), options...) },
		"binary": func(options ...Option) (*Catalog, error) { return LoadCompiled(binary.Bytes(), options...) },
	}
	for name, load := range loaders {
		t.Run(name, func(t *testing.T) {
			for _, option := range []Option{
				nil, WithFallbacks("@"), WithFallbacks("ja"),
				WithLocaleFallbacks(map[string][]string{"@": {"de"}}),
				WithLocaleFallbacks(map[string][]string{"ja": {"de"}}),
				WithLocaleFallbacks(map[string][]string{"fr": {"@"}}),
				WithLocaleFallbacks(map[string][]string{"fr": {"ja"}}),
				WithLocaleFallbacks(map[string][]string{"fr": {}, "FR": {"de"}}),
			} {
				if got, err := load(option); err == nil || got != nil {
					t.Fatalf("invalid option published a catalog: %v, %v", got, err)
				}
			}
			got, err := load(WithFallbacks("de"))
			if err != nil || got.Translations("fr-CA", "Menu")("shared") != "German" {
				t.Fatalf("valid fallback failed: %v", err)
			}
		})
	}
}

// TestFallbackOptionOwnership snapshots input and permits concurrent reuse without catalog mutation.
func TestFallbackOptionOwnership(t *testing.T) {
	shared := []string{"it"}
	rules := map[string][]string{"fr-CA": {"de"}}
	options := []Option{WithFallbacks(shared...), WithLocaleFallbacks(rules)}
	shared[0] = "@"
	rules["fr-CA"][0] = "@"
	delete(rules, "fr-CA")
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			catalog, err := New("en", fallbackSources(), options...)
			if err != nil {
				t.Error(err)
				return
			}
			if got := catalog.Translations("fr-CA", "Menu")("rule"); got != "German" {
				t.Errorf("configuration input changed the fallback: %q", got)
			}
		})
	}
	group.Wait()
}

// TestFallbackSerialization treats fallback options as runtime policy, preserving the artifact format.
func TestFallbackSerialization(t *testing.T) {
	plain, err := New("en", fallbackSources())
	if err != nil {
		t.Fatal(err)
	}
	configured, err := New("en", fallbackSources(), WithFallbacks("de"))
	if err != nil {
		t.Fatal(err)
	}
	var want, got bytes.Buffer
	if err := plain.WriteCompiled(&want); err != nil {
		t.Fatal(err)
	}
	if err := configured.WriteCompiled(&got); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(want.Bytes(), got.Bytes()) {
		t.Fatal("runtime configuration changed the compiled artifact")
	}
	var generated bytes.Buffer
	if err := configured.GenerateGo(&generated, "locales", "NewCatalog"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(generated.String(), "options ...intl.Option") ||
		!strings.Contains(generated.String(), "options...)") {
		t.Fatal("generated constructor cannot accept runtime options")
	}
}
