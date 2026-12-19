package intl

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"strings"

	"github.com/waterkyuu/go-intl/internal/toml"
	"github.com/waterkyuu/go-intl/internal/yaml"
	"golang.org/x/text/language"
)

// Source holds messages for a single locale. Catalog construction combines sources.
type Source struct {
	// locale is the source language tag, including optional region or script subtags.
	locale string
	// messages maps dotted keys to untranslated message patterns for compilation.
	messages map[string]string
	// origin identifies a filesystem source in diagnostics and is empty for Go definitions.
	origin string
}

// Define snapshots dotted message keys from native Go code for use with New.
func Define(locale string, messages map[string]string) Source {
	return Source{locale: locale, messages: maps.Clone(messages)}
}

// LoadFS reads catalog files from an fs.FS, including embed.FS and os.DirFS.
// Each path.Match pattern must match. Overlapping patterns load each file once.
// Use a BCP 47 tag as the basename, for example "locales/pt-BR.toml".
// JSON, TOML and YAML accept nested objects with string leaves or dotted keys.
// CSV requires the header "key,message" followed by one dotted key and message per row.
func LoadFS(fsys fs.FS, patterns ...string) ([]Source, error) {
	return loadFS(fsys, patterns, loadSource)
}

// LoadNamespacesFS reads files named <locale>/<namespace>.<format> from an fs.FS.
// The immediate parent directory is a BCP 47 tag, and the filename stem is a
// case-sensitive dotted namespace. For example, "en/auth.json" containing
// {"title":"Sign in"} defines "auth.title" in English; do not repeat the
// namespace inside the file. All LoadFS formats and glob rules apply.
// New checks duplicate keys and compiles patterns across the returned sources.
func LoadNamespacesFS(fsys fs.FS, patterns ...string) ([]Source, error) {
	return loadFS(fsys, patterns, loadNamespaceSource)
}

// loadFS shares file matching, deduplication and all-or-nothing loading across layouts.
func loadFS(fsys fs.FS, patterns []string, load func(fs.FS, string) (Source, error)) ([]Source, error) {
	if fsys == nil {
		return nil, errors.New("load locales: nil filesystem")
	}
	if len(patterns) == 0 {
		return nil, errors.New("load locales: a filename or glob is required")
	}
	loaded := make(map[string]struct{})
	sources := make([]Source, 0, len(patterns))
	for _, pattern := range patterns {
		names, err := fs.Glob(fsys, pattern)
		if err != nil {
			return nil, fmt.Errorf("match locale files %q: %w", pattern, err)
		}
		if len(names) == 0 {
			return nil, fmt.Errorf("match locale files %q: %w", pattern, fs.ErrNotExist)
		}
		for _, name := range names {
			if _, ok := loaded[name]; ok {
				continue
			}
			src, err := load(fsys, name)
			if err != nil {
				return nil, fmt.Errorf("load locale file %q: %w", name, err)
			}
			loaded[name] = struct{}{}
			sources = append(sources, src)
		}
	}
	return sources, nil
}

// loadSource derives the language from the filename and owns the decoded strings.
func loadSource(fsys fs.FS, name string) (Source, error) {
	ext := path.Ext(name)
	locale := strings.TrimSuffix(path.Base(name), ext)
	return readSource(fsys, name, locale)
}

// loadNamespaceSource derives a locale from the parent and prefixes each decoded key.
func loadNamespaceSource(fsys fs.FS, name string) (Source, error) {
	namespace := strings.TrimSuffix(path.Base(name), path.Ext(name))
	if !validMessageKey(namespace) {
		return Source{}, fmt.Errorf("invalid namespace %q", namespace)
	}
	locale := path.Base(path.Dir(name))
	source, err := readSource(fsys, name, locale)
	if err != nil {
		return Source{}, err
	}
	messages := make(map[string]string, len(source.messages))
	for key, message := range source.messages {
		messages[namespace+"."+key] = message
	}
	source.messages = messages
	return source, nil
}

// readSource validates the supplied locale and decodes a file without changing its keys.
func readSource(fsys fs.FS, name, locale string) (Source, error) {
	ext := path.Ext(name)
	if _, err := language.Parse(locale); err != nil {
		return Source{}, fmt.Errorf("parse locale %q: %w", locale, err)
	}
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return Source{}, err
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	messages := make(map[string]string)
	var object map[string]any
	switch strings.ToLower(ext) {
	case ".json":
		err = readJSONMessages(data, messages)
	case ".toml":
		object, err = toml.Parse(data)
	case ".yaml", ".yml":
		object, err = yaml.Catalog(data)
	case ".csv":
		err = readCSVMessages(data, messages)
	default:
		err = fmt.Errorf("unsupported catalog extension %q", ext)
	}
	if err != nil {
		return Source{}, err
	}
	if object != nil {
		messages = make(map[string]string, messageCount(object))
		if err := flattenMessages(messages, "", object); err != nil {
			return Source{}, err
		}
	}
	return Source{locale: locale, messages: messages, origin: name}, nil
}

// validMessageKey requires each component of a dotted key to contain visible text.
func validMessageKey(key string) bool {
	for segment := range strings.SplitSeq(key, ".") {
		if strings.TrimSpace(segment) == "" {
			return false
		}
	}
	return true
}

// childKey combines a namespace and a relative key after validating the suffix.
func childKey(prefix, key string) (string, error) {
	if !validMessageKey(key) {
		return "", fmt.Errorf("invalid message key %q under %q", key, prefix)
	}
	if prefix == "" {
		return key, nil
	}
	return prefix + "." + key, nil
}

// putMessage rejects collisions between flattened paths, including identical translations.
func putMessage(messages map[string]string, key, value string) error {
	if _, ok := messages[key]; ok {
		return fmt.Errorf("duplicate message key %q", key)
	}
	messages[key] = value
	return nil
}

// messageCount sizes the output once even when most messages share a namespace.
func messageCount(object map[string]any) int {
	count := len(object)
	for _, child := range object {
		if nested, ok := child.(map[string]any); ok {
			count += messageCount(nested) - 1
		}
	}
	return count
}

// flattenMessages walks decoded TOML or YAML tables and requires string leaves.
func flattenMessages(messages map[string]string, prefix string, object map[string]any) error {
	for key, child := range object {
		full, err := childKey(prefix, key)
		if err != nil {
			return err
		}
		switch value := child.(type) {
		case string:
			err = putMessage(messages, full, value)
		case map[string]any:
			err = flattenMessages(messages, full, value)
		default:
			return fmt.Errorf("message %q must be a string or mapping", full)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// readJSONMessages tokenizes an object so duplicate fields remain observable.
func readJSONMessages(data []byte, messages map[string]string) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') {
		return errors.New("expected a JSON object")
	}
	if err = readJSONObject(dec, "", messages); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after JSON object")
	}
	return nil
}

// readJSONObject consumes all key/value pairs and the closing brace.
func readJSONObject(dec *json.Decoder, prefix string, messages map[string]string) error {
	seen := make(map[string]struct{})
	for dec.More() {
		field, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := field.(string)
		if !ok {
			return errors.New("expected a JSON object key")
		}
		full, err := childKey(prefix, key)
		if err != nil {
			return err
		}
		if _, exists := seen[key]; exists {
			return fmt.Errorf("duplicate JSON key %q", full)
		}
		seen[key] = struct{}{}
		value, err := dec.Token()
		if err != nil {
			return err
		}
		switch value := value.(type) {
		case string:
			err = putMessage(messages, full, value)
		case json.Delim:
			if value != '{' {
				return fmt.Errorf("message %q must be a string or object", full)
			}
			err = readJSONObject(dec, full, messages)
		default:
			return fmt.Errorf("message %q must be a string or object", full)
		}
		if err != nil {
			return err
		}
	}
	_, err := dec.Token()
	return err
}

// readCSVMessages accepts RFC 4180 quoting and preserves whitespace in translations.
func readCSVMessages(data []byte, messages map[string]string) error {
	dec := csv.NewReader(bytes.NewReader(data))
	dec.FieldsPerRecord = 2
	dec.ReuseRecord = true
	header, err := dec.Read()
	if err != nil {
		return fmt.Errorf("read CSV header: %w", err)
	}
	if header[0] != "key" || header[1] != "message" {
		return errors.New("expected CSV header key,message")
	}
	for {
		row, err := dec.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if !validMessageKey(row[0]) {
			return fmt.Errorf("invalid message key %q", row[0])
		}
		if err = putMessage(messages, row[0], row[1]); err != nil {
			return err
		}
	}
}

// Messages returns an editable copy of the source's original patterns.
func (s Source) Messages() map[string]string { return maps.Clone(s.messages) }

// Locale returns the BCP 47 locale identifier supplied with this source.
func (s Source) Locale() string { return s.locale }
