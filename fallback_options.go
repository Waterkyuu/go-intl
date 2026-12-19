package intl

import (
	"fmt"
	"maps"
	"slices"

	"github.com/bep/golocales"
	"golang.org/x/text/language"
)

// Option configures a catalog during construction.
type Option func(*catalogOptions)

// catalogOptions holds the runtime settings for one catalog.
type catalogOptions struct {
	// dates resolves the date and time patterns for a message's language.
	dates func(language.Tag) golocales.Translator
	// shared lists fallback languages consulted after locale-specific candidates.
	shared []string
	// locales replaces automatic parent lookup for each explicitly configured locale.
	locales map[string][]string
}

// WithFallbacks sets the shared fallback list in priority order, before the default locale.
// Locales must be loaded in the catalog. Repeated calls replace the shared list.
// Entries do not expand parents. The default is appended automatically as the final fallback.
// The option snapshots its arguments and can be reused across catalog constructions.
func WithFallbacks(locales ...string) Option {
	shared := slices.Clone(locales)
	return func(options *catalogOptions) {
		options.shared = shared
	}
}

// WithLocaleFallbacks sets fallback lists keyed by the selected, loaded locale.
// Each list replaces that locale's automatic parents and precedes shared fallbacks.
// Lists are literal: their languages do not expand parents or follow other rules.
// An empty list skips automatic parents. All keys and values must be loaded locales.
// The option snapshots the map and slices; repeated calls replace all locale rules.
func WithLocaleFallbacks(rules map[string][]string) Option {
	locales := make(map[string][]string, len(rules))
	for locale, fallbacks := range rules {
		locales[locale] = slices.Clone(fallbacks)
	}
	return func(options *catalogOptions) {
		options.locales = locales
	}
}

// configure binds runtime formatters and precomputes lookup chains before publication.
func (c *Catalog) configure(indices map[language.Tag]int, options []Option) error {
	var config catalogOptions
	for i, option := range options {
		if option == nil {
			return fmt.Errorf("catalog option %d is nil", i)
		}
		option(&config)
	}
	shared, err := resolveFallbacks(config.shared, indices)
	if err != nil {
		return fmt.Errorf("shared fallbacks: %w", err)
	}
	rules := make(map[int][]int, len(config.locales))
	for _, name := range slices.Sorted(maps.Keys(config.locales)) {
		idx, err := resolveFallbackLocale(name, indices)
		if err != nil {
			return fmt.Errorf("fallback rule %q: %w", name, err)
		}
		if _, exists := rules[idx]; exists {
			return fmt.Errorf("duplicate fallback rule for locale %q", c.locales[idx].tag)
		}
		fallbacks, err := resolveFallbacks(config.locales[name], indices)
		if err != nil {
			return fmt.Errorf("fallback rule %q: %w", name, err)
		}
		rules[idx] = fallbacks
	}
	for i := range c.locales {
		d := &c.locales[i]
		if config.dates != nil {
			d.dates = config.dates(d.tag)
		} else if d.dateKey != "" {
			return fmt.Errorf(
				"locale %s key %q: date and time placeholders require intl.WithDateTime()",
				d.tag,
				d.dateKey,
			)
		}
		chain := []int{i}
		if fallbacks, exists := rules[i]; exists {
			for _, idx := range fallbacks {
				chain = c.appendFallback(chain, idx)
			}
		} else {
			chain = c.appendFallbackParents(chain, d.tag, indices)
		}
		for _, idx := range shared {
			chain = c.appendFallback(chain, idx)
		}
		// Keep the default's parents reachable, but the default itself must be the
		// final fallback even if a parent or explicit list mentioned it earlier.
		if i != c.defaultIndex {
			chain = c.appendFallbackParents(chain, c.locales[c.defaultIndex].tag, indices)
			chain = append(chain, c.defaultIndex)
		}
		d.chain = chain
	}
	return nil
}

// resolveFallbacks validates an ordered list against exact registered language tags.
func resolveFallbacks(names []string, indices map[language.Tag]int) ([]int, error) {
	fallbacks := make([]int, 0, len(names))
	for _, name := range names {
		idx, err := resolveFallbackLocale(name, indices)
		if err != nil {
			return nil, err
		}
		fallbacks = append(fallbacks, idx)
	}
	return fallbacks, nil
}

// resolveFallbackLocale canonicalizes a locale and rejects missing translation sources.
func resolveFallbackLocale(name string, indices map[language.Tag]int) (int, error) {
	tag, err := language.Parse(name)
	if err != nil {
		return 0, fmt.Errorf("locale %q: %w", name, err)
	}
	idx, exists := indices[tag]
	if !exists {
		return 0, fmt.Errorf("locale %q has no source", name)
	}
	return idx, nil
}

// appendFallback adds each non-default locale once, leaving the default for the final step.
func (c *Catalog) appendFallback(chain []int, idx int) []int {
	if idx == c.defaultIndex || slices.Contains(chain, idx) {
		return chain
	}
	return append(chain, idx)
}

// appendFallbackParents visits registered CLDR parents without introducing explicit rules.
func (c *Catalog) appendFallbackParents(chain []int, tag language.Tag, indices map[language.Tag]int) []int {
	for parent := tag.Parent(); parent != language.Und; parent = parent.Parent() {
		if idx, exists := indices[parent]; exists {
			chain = c.appendFallback(chain, idx)
		}
	}
	return chain
}
