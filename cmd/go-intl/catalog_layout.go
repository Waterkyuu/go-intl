package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	intl "github.com/waterkyuu/go-intl"
)

// validateCatalogLayout keeps every command's explicit layout choices consistent.
func validateCatalogLayout(layout string) error {
	if layout != "files" && layout != "namespaces" {
		return fmt.Errorf("unknown catalog layout %q; expected files or namespaces", layout)
	}
	return nil
}

// readCatalog loads exactly one explicit file using the selected library layout rules.
func readCatalog(filename, layout string) (intl.Source, error) {
	if layout == "namespaces" {
		// A bare filename inside a locale directory still gets its locale from that logical directory.
		path, err := filepath.Abs(filename)
		if err != nil {
			return intl.Source{}, fmt.Errorf("resolve catalog %q: %w", filename, err)
		}
		filename = path
	}
	dir := filepath.Dir(filename)
	name := filepath.Base(filename)
	root := dir
	load := intl.LoadFS
	if layout == "namespaces" {
		name = filepath.ToSlash(filepath.Join(filepath.Base(dir), name))
		root = filepath.Dir(dir)
		load = intl.LoadNamespacesFS
	}
	// A single-file command must not expand a pattern and silently return only its first match.
	if strings.ContainsAny(name, "*?[") {
		return intl.Source{}, fmt.Errorf("expected a single locale filename, got %q", filename)
	}
	sources, err := load(os.DirFS(root), name)
	if err != nil {
		return intl.Source{}, fmt.Errorf("read %q: %w", filename, err)
	}
	return sources[0], nil
}

// catalogNamespace returns the case-sensitive, possibly dotted namespace encoded by a filename.
func catalogNamespace(filename string) string {
	return strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
}

// validateExtractNamespace requires a namespace that can be represented by one namespace filename.
func validateExtractNamespace(namespace string) error {
	if strings.ContainsAny(namespace, `/\*?[`) {
		return fmt.Errorf("invalid extraction namespace %q: use a dotted namespace, not a path or glob", namespace)
	}
	for segment := range strings.SplitSeq(namespace, ".") {
		if strings.TrimSpace(segment) == "" {
			return fmt.Errorf("extract -layout namespaces requires a valid -namespace, got %q", namespace)
		}
	}
	return nil
}

// relativeNamespaceMessages selects a dotted namespace and removes exactly one complete prefix.
func relativeNamespaceMessages(messages map[string]string, namespace string) (map[string]string, error) {
	prefix := namespace + "."
	relative := make(map[string]string)
	for key, text := range messages {
		if short, found := strings.CutPrefix(key, prefix); found {
			relative[short] = text
		}
	}
	if len(relative) == 0 {
		return nil, fmt.Errorf("no messages for namespace %q", namespace)
	}
	return relative, nil
}
