package intl

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// argumentKind records the value families used by a message, independently of formatting styles.
type argumentKind uint8

const (
	// argumentValue accepts ordinary interpolation and select values.
	argumentValue argumentKind = 1 << iota
	// argumentNumber requires a numeric value for formatting or plural selection.
	argumentNumber
	// argumentDateTime requires time.Time for date or time formatting.
	argumentDateTime
	// argumentTag requires a rich-text callback.
	argumentTag
)

// ValidateTranslations checks every locale against the catalog's default locale without fallback.
// Targets must contain every default key and the same argument names and value families,
// including rich-text callbacks. Extra target keys are allowed. Empty translations are present
// but must still preserve the default message's arguments. All branches are inspected;
// argument order, repetition, formatting styles and branch selectors may differ.
// Diagnostics are ordered by locale, key and argument name. New does not call this method.
func (c *Catalog) ValidateTranslations() error {
	base := &c.locales[c.defaultIndex]
	keys := slices.Sorted(maps.Keys(base.keys))
	signatures := make(map[string]map[string]argumentKind, len(keys))
	for _, key := range keys {
		signatures[key] = base.programs[base.keys[key]].argumentKinds()
	}
	locales := slices.Clone(c.locales)
	slices.SortFunc(locales, func(a, b dictionary) int {
		return strings.Compare(a.tag.String(), b.tag.String())
	})
	diagnostics := []string{}
	for _, locale := range locales {
		if locale.tag == base.tag {
			continue
		}
		for _, key := range keys {
			index, ok := locale.keys[key]
			if !ok {
				diagnostics = append(diagnostics, fmt.Sprintf("%s: missing %q", locale.tag, key))
				continue
			}
			for _, issue := range compareArguments(signatures[key], locale.programs[index].argumentKinds()) {
				diagnostics = append(diagnostics, fmt.Sprintf("%s: key %q: %s", locale.tag, key, issue))
			}
		}
	}
	if len(diagnostics) == 0 {
		return nil
	}
	return errors.New(strings.Join(diagnostics, "\n"))
}

// argumentKinds collects names from every branch using the compiler's decoded instructions.
func (m compiledMessage) argumentKinds() map[string]argumentKind {
	kinds := map[string]argumentKind{}
	if m.plain != nil {
		for _, arg := range m.plain.args {
			kinds[arg.key] = argumentValue
		}
	}
	for _, op := range m.code {
		var kind argumentKind
		switch op.kind {
		case opValue, opSelect:
			kind = argumentValue
		case opNumber, opInteger, opPercent, opPlural, opOrdinal:
			kind = argumentNumber
		case opDate, opTime:
			kind = argumentDateTime
		case opTag:
			kind = argumentTag
		default:
			continue
		}
		kinds[op.text] |= kind
	}
	for name, kind := range kinds {
		// Interpolating an already typed value adds no requirement to its value family.
		if kind != argumentValue {
			kinds[name] = kind &^ argumentValue
		}
	}
	return kinds
}

// compareArguments reports missing, extra and differently typed names in lexical order.
func compareArguments(base, target map[string]argumentKind) []string {
	names := make(map[string]struct{}, len(base)+len(target))
	for name := range base {
		names[name] = struct{}{}
	}
	for name := range target {
		names[name] = struct{}{}
	}
	issues := []string{}
	for _, name := range slices.Sorted(maps.Keys(names)) {
		want, hasBase := base[name]
		got, hasTarget := target[name]
		switch {
		case !hasTarget:
			issues = append(issues, fmt.Sprintf("missing %s %q", want.label(), name))
		case !hasBase:
			issues = append(issues, fmt.Sprintf("unexpected %s %q", got.label(), name))
		case want != got:
			issues = append(issues, fmt.Sprintf("argument %q: expected %s, got %s", name, want, got))
		}
	}
	return issues
}

// label distinguishes missing or extra callbacks from ordinary named values in diagnostics.
func (k argumentKind) label() string {
	if k&argumentTag != 0 {
		return "rich-text tag"
	}
	return "argument"
}

// String describes the value families required by all uses of one name.
func (k argumentKind) String() string {
	names := []string{}
	if k&argumentValue != 0 {
		names = append(names, "value")
	}
	if k&argumentNumber != 0 {
		names = append(names, "number")
	}
	if k&argumentDateTime != 0 {
		names = append(names, "date/time")
	}
	if k&argumentTag != 0 {
		names = append(names, "rich-text callback")
	}
	return strings.Join(names, " + ")
}
