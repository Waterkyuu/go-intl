package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	intl "github.com/waterkyuu/go-intl"
)

// TestCompileCommand exercises directory expansion, all loaders, deduplication and deterministic output.
func TestCompileCommand(t *testing.T) {
	dir := t.TempDir()
	putFixture(t, dir, "en.json", `{"Menu":{"hello":"Hi {name}","items":"{n, plural, other {#}}"}}`)
	putFixture(t, dir, "fr.yaml", "Menu:\n  hello: Bonjour {name}\n")
	putFixture(t, dir, "de.toml", "[Menu]\nhello = 'Hallo {name}'\n")
	putFixture(t, dir, "es.csv", "key,message\nMenu.hello,Hola {name}\n")
	putFixture(t, dir, "it.yml", "Menu:\n  hello: Ciao {name}\n")
	putFixture(t, dir, "README.md", "Not a catalog")
	args := []string{"compile", "-default", "en", "-package", "translations", "-func", "Load", dir}
	var expected bytes.Buffer
	if err := run(args, &expected); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(expected.String(), "package translations") ||
		!strings.Contains(expected.String(), "func Load() (*intl.Catalog, error)") {
		t.Fatalf("unexpected generated declarations: %s", expected.String())
	}
	var duplicate bytes.Buffer
	if err := run(append(args, filepath.Join(dir, "*.json")), &duplicate); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(expected.Bytes(), duplicate.Bytes()) {
		t.Fatal("overlapping inputs changed generated data")
	}
	output := filepath.Join(dir, "locales_gen.go")
	args = []string{"compile", "-default", "en", "-package", "translations", "-func", "Load", "-out", output, dir}
	var stdout bytes.Buffer
	if err := run(args, &stdout); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil || !bytes.Equal(data, expected.Bytes()) || stdout.Len() != 0 {
		t.Fatalf("file output differs: %v", err)
	}
	if err := run(args, &stdout); err != nil {
		t.Fatalf("regeneration failed: %v", err)
	}
}

// TestCompileGeneratedPackage builds and runs generated data against the actual public runtime API.
func TestCompileGeneratedPackage(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "locales")
	putFixture(t, input, "en/Menu.json", `{
		"hello":"Hi {name}", "empty":"", "literal":"'{quoted}'",
		"items":"{n, plural, offset:1 =0 {none} one {one} other {# guests}}",
		"rich":"<b>{name}</b>", "number":"{n, number}", "date":"{d, date, short}"
	}`)
	putFixture(t, input, "fr/Menu.yaml", "hello: Bonjour {name}\n")
	output := filepath.Join(dir, "locales_gen.go")
	args := []string{"compile", "-default", "en", "-layout", "namespaces", "-out", output, input}
	if err := run(args, io.Discard); err != nil {
		t.Fatal(err)
	}
	var direct bytes.Buffer
	if err := run([]string{"compile", "-default", "en", "-layout", "namespaces",
		filepath.Join(input, "*", "*")}, &direct); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil || !bytes.Equal(data, direct.Bytes()) {
		t.Fatalf("directory and glob output differ: %v", err)
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	putFixture(t, dir, "go.mod", "module example.com/aot-test\n\ngo 1.25.0\n\n"+
		"require github.com/waterkyuu/go-intl v0.0.0\n\n"+
		"replace github.com/waterkyuu/go-intl => "+strconv.Quote(root)+"\n")
	putFixture(t, dir, "locales_test.go", `package locales
import (
    "testing"
    "time"
    intl "github.com/waterkyuu/go-intl"
)
// TestGenerated checks all representations through the generated public constructor.
func TestGenerated(t *testing.T) {
    c, err := NewCatalog()
    if err != nil { t.Fatal(err) }
    view := c.Match("fr-CA, en;q=0.5").Scope("Menu")
    if got := view.Text("hello", intl.Values{"name":"Ada"}); got != "Bonjour Ada" { t.Fatal(got) }
    if got := view.Text("items", intl.Values{"n":4}); got != "3 guests" { t.Fatal(got) }
    if got := view.Text("rich", intl.Values{"name":"Ada", "b":func(s string) string { return "["+s+"]" }}); got != "[Ada]" { t.Fatal(got) }
    if got := view.Text("number", intl.Values{"n":1234}); got != "1,234" { t.Fatal(got) }
    if got := view.Text("literal"); got != "{quoted}" { t.Fatal(got) }
    if !view.Has("empty") || view.Text("empty") != "" { t.Fatal("empty fallback") }
    if raw, ok := view.Raw("literal"); !ok || raw != "'{quoted}'" { t.Fatal(raw, ok) }
    if _, err := view.Format("date", intl.Values{"d":time.Date(2026, 5, 4, 18, 15, 0, 0, time.UTC)}); err != nil { t.Fatal(err) }
}
`)
	command := exec.Command("go", "test", "-mod=mod", ".")
	command.Dir = dir
	command.Env = append(os.Environ(), "GOWORK=off")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated package failed: %v\n%s", err, output)
	}
}

// TestCompileFailures keeps an existing artifact intact when input or generation fails.
func TestCompileFailures(t *testing.T) {
	dir := t.TempDir()
	valid := putFixture(t, dir, "en.json", `{"x":"Hi {name}"}`)
	invalid := putFixture(t, dir, "bad/en.json", `{"x":"{broken"}`)
	duplicate := putFixture(t, dir, "duplicate/en.json", `{"x":"Again"}`)
	output := putFixture(t, dir, "locales_gen.go", "original artifact")
	for _, args := range [][]string{
		{valid}, {"-default", "en"}, {"-default", "en", "-layout", "bad", valid},
		{"-default", "@", valid}, {"-default", "fr", valid},
		{"-default", "en", "-package", "for", valid}, {"-default", "en", "-func", "error", valid},
		{"-default", "en", invalid}, {"-default", "en", valid, duplicate},
		{"-default", "en", "-format", "unknown", valid},
		{"-default", "en", "-format", "binary", invalid},
		{"-default", "en", "-format", "binary", valid, duplicate},
		{"-default", "en", filepath.Join(dir, "missing.json")},
		{"-default", "en", "["}, {"-default", "en", filepath.Dir(duplicate) + "/missing"},
		{"-default", "en", t.TempDir()},
	} {
		var stdout bytes.Buffer
		command := append([]string{"compile", "-out", output}, args...)
		if err := run(command, &stdout); err == nil || stdout.Len() != 0 {
			t.Fatalf("%v returned %v and %q", args, err, stdout.String())
		}
		data, err := os.ReadFile(output)
		if err != nil || string(data) != "original artifact" {
			t.Fatalf("failure replaced artifact: %v", err)
		}
	}
	if err := run([]string{"compile", "-default", "en", "-out", valid, valid}, io.Discard); err == nil {
		t.Fatal("source overwrite accepted")
	}
	if err := run(
		[]string{"compile", "-default", "en", valid},
		compileFailWriter{},
	); !errors.Is(
		err,
		io.ErrClosedPipe,
	) {
		t.Fatalf("stdout error lost: %v", err)
	}
	if err := run([]string{"compile", "-default", "en", "-out", dir, valid}, io.Discard); err == nil {
		t.Fatal("accepted directory output")
	}
	if err := run([]string{"compile", "-default", "en", "-out", filepath.Join(dir, "missing", "out.go"), valid},
		io.Discard); err == nil {
		t.Fatal("accepted missing output parent")
	}
	var help bytes.Buffer
	if err := run([]string{"compile", "-h"}, &help); err != nil || !strings.Contains(help.String(), "compile") {
		t.Fatalf("compile help failed: %v", err)
	}
}

// TestCompileSourceAliases rejects output paths that reach a source through a link or directory alias.
func TestCompileSourceAliases(t *testing.T) {
	for _, format := range []string{"go", "binary"} {
		for _, alias := range []string{"directory symlink", "file symlink", "hard link"} {
			t.Run(format+"/"+alias, func(t *testing.T) {
				dir := t.TempDir()
				source := putFixture(t, dir, "source/en.json", `{"hello":"Hello"}`)
				output := filepath.Join(dir, "output.json")
				var err error
				switch alias {
				case "directory symlink":
					link := filepath.Join(dir, "linked")
					err = os.Symlink(filepath.Dir(source), link)
					output = filepath.Join(link, "en.json")
				case "file symlink":
					err = os.Symlink(source, output)
				case "hard link":
					err = os.Link(source, output)
				}
				if err != nil {
					t.Skipf("cannot create source alias: %v", err)
				}
				args := []string{"compile", "-default", "en", "-format", format, "-out", output, source}
				if err := run(args, io.Discard); err == nil || !strings.Contains(err.Error(), "overwrite a source") {
					t.Fatalf("source alias was not rejected: %v", err)
				}
				data, err := os.ReadFile(source)
				if err != nil || string(data) != `{"hello":"Hello"}` {
					t.Fatalf("source was changed through an alias: %q, %v", data, err)
				}
			})
		}
	}
}

// TestCompileBinaryCommand checks disk and stdout artifacts for both supported input layouts.
func TestCompileBinaryCommand(t *testing.T) {
	for _, layout := range []string{"files", "namespaces"} {
		t.Run(layout, func(t *testing.T) {
			dir := t.TempDir()
			if layout == "files" {
				putFixture(t, dir, "en.json", `{"auth":{"hello":"Hi {name}"}}`)
				putFixture(t, dir, "fr.yaml", "auth:\n  hello: Bonjour {name}\n")
			} else {
				putFixture(t, dir, "en/auth.json", `{"hello":"Hi {name}"}`)
				putFixture(t, dir, "fr/auth.yaml", "hello: Bonjour {name}\n")
			}
			args := []string{"compile", "-default", "en", "-format", "binary", "-layout", layout}
			var stdout bytes.Buffer
			if err := run(append(args, dir), &stdout); err != nil {
				t.Fatal(err)
			}
			catalog, err := intl.LoadCompiled(stdout.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			if got := catalog.Translations("fr-CA", "auth")("hello", intl.Values{"name": "Ada"}); got != "Bonjour Ada" {
				t.Fatalf("binary stdout returned %q", got)
			}
			path := filepath.Join(dir, "locales.intl")
			if err := run(append(args, "-out", path, dir), io.Discard); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(data, stdout.Bytes()) {
				t.Fatalf("binary file and stdout differ: %v", err)
			}
			if _, err := intl.LoadCompiled(data); err != nil {
				t.Fatal(err)
			}
			if err := run(append(args, dir), compileFailWriter{}); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("binary writer error lost its cause: %v", err)
			}
		})
	}
}

// compileFailWriter simulates a failed standard output stream.
type compileFailWriter struct{}

// Write rejects the generated output without accepting any bytes.
func (compileFailWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
