// Command go-intl extracts, merges, validates and precompiles message catalogs.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	intl "github.com/waterkyuu/go-intl"
	"golang.org/x/text/language"
)

// usage describes each command and the output destination.
const usage = `Usage:
  go-intl extract [-locale en] [-layout files|namespaces] [-namespace auth] [file.go|directory ...]
      Write Go messages as JSON to stdout; namespaces requires -namespace
  go-intl merge [-layout files|namespaces] -base locale-file target-file
      Fill missing target keys and write JSON to stdout
  go-intl check [-layout files|namespaces] -base locale-file [target-file ...]
      Compile messages and report missing keys
  go-intl compile -default en [-format go|binary] [-package locales] [-func NewCatalog] [-layout files|namespaces] [-out file] path ...
`

// main reports command failures on stderr and sets a nonzero process exit code.
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run dispatches CLI arguments; only compile with -out writes a file.
func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("expected a command; run go-intl help for usage")
	}
	if slices.Contains([]string{"help", "-h", "--help"}, args[0]) {
		_, err := io.WriteString(out, usage)
		return err
	}
	if args[0] == "compile" {
		return runCompile(args[1:], out)
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	layout := flags.String("layout", "files", "catalog layout: files or namespaces")
	var base, locale, namespace string
	switch args[0] {
	case "extract":
		flags.StringVar(&locale, "locale", "en", "locale to extract")
		flags.StringVar(&namespace, "namespace", "", "namespace to extract as relative keys")
	case "merge", "check":
		flags.StringVar(&base, "base", "", "reference catalog file")
	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, err = io.WriteString(out, usage)
		}
		return err
	}
	if err := validateCatalogLayout(*layout); err != nil {
		return err
	}
	if args[0] == "extract" {
		if *layout == "namespaces" {
			if err := validateExtractNamespace(namespace); err != nil {
				return err
			}
		} else if namespace != "" {
			return errors.New("extract -namespace requires -layout namespaces")
		}
		messages, err := extract(locale, flags.Args())
		if err != nil {
			return err
		}
		if *layout == "namespaces" {
			messages, err = relativeNamespaceMessages(messages, namespace)
			if err != nil {
				return err
			}
		}
		return writeJSON(out, messages)
	}
	if base == "" {
		return fmt.Errorf("%s requires -base", args[0])
	}
	reference, err := readCatalog(base, *layout)
	if err != nil {
		return err
	}
	if args[0] == "check" {
		return check(
			reference,
			base,
			flags.Args(),
			*layout,
		)
	}
	if flags.NArg() != 1 {
		return errors.New("merge requires exactly one target locale file")
	}
	target, err := readCatalog(flags.Arg(0), *layout)
	if err != nil {
		return err
	}
	if *layout == "namespaces" && catalogNamespace(base) != catalogNamespace(flags.Arg(0)) {
		return errors.New("merge requires matching base and target namespaces")
	}
	for _, source := range []intl.Source{reference, target} {
		if _, err := intl.New(source.Locale(), source); err != nil {
			return err
		}
	}
	merged := reference.Messages()
	maps.Copy(merged, target.Messages())
	if *layout == "namespaces" && len(merged) > 0 {
		// Both files have the same namespace, so strip it once to keep the output reloadable.
		merged, err = relativeNamespaceMessages(merged, catalogNamespace(base))
		if err != nil {
			return err
		}
	}
	return writeJSON(out, merged)
}

// check validates all source patterns and requires every target locale to cover the base keys.
func check(base intl.Source, basePath string, filenames []string, layout string) error {
	path, err := filepath.Abs(basePath)
	if err != nil {
		return err
	}
	seen := map[string]struct{}{path: {}}
	sources := make([]intl.Source, 1, len(filenames)+1)
	sources[0] = base
	defaultTag := language.Make(base.Locale()).String()
	available := map[string]map[string]string{defaultTag: base.Messages()}
	for _, name := range filenames {
		path, err := filepath.Abs(name)
		if err != nil {
			return err
		}
		if _, exists := seen[path]; exists {
			continue
		}
		seen[path] = struct{}{}
		source, err := readCatalog(path, layout)
		if err != nil {
			return err
		}
		sources = append(sources, source)
		tag := language.Make(source.Locale()).String()
		if available[tag] == nil {
			available[tag] = source.Messages()
		} else {
			maps.Copy(available[tag], source.Messages())
		}
	}
	if _, err := intl.New(base.Locale(), sources...); err != nil {
		return err
	}
	keys := slices.Sorted(maps.Keys(available[defaultTag]))
	missing := []string{}
	for _, tag := range slices.Sorted(maps.Keys(available)) {
		for _, key := range keys {
			if _, ok := available[tag][key]; !ok {
				missing = append(missing, fmt.Sprintf("%s: missing %q", tag, key))
			}
		}
	}
	if len(missing) > 0 {
		return errors.New(strings.Join(missing, "\n"))
	}
	return nil
}

// writeJSON emits flat keys in the lexical order guaranteed by encoding/json.
func writeJSON(out io.Writer, messages map[string]string) error {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(messages)
}
