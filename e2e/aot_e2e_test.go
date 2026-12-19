package e2e_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// aotEnvironment owns the repository location and CLI binary shared by one end-to-end test.
type aotEnvironment struct {
	// root locates the library, CLI source and README examples.
	root string
	// cli is built from the current working tree and removed with the parent test's temporary files.
	cli string
}

// newAOTEnvironment builds the real CLI once without installing or changing the user's executable.
func newAOTEnvironment(t *testing.T) aotEnvironment {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	env := aotEnvironment{root: root, cli: filepath.Join(t.TempDir(), "go-intl")}
	command := exec.Command("go", "build", "-o", env.cli, "./cmd/go-intl")
	command.Dir = root
	command.Env = append(os.Environ(), "GOWORK=off")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}
	return env
}

// runCLI executes the actual command entry point and returns its standard output.
func (e aotEnvironment) runCLI(t *testing.T, args []string) []byte {
	t.Helper()
	command := exec.Command(e.cli, args...)
	command.Dir = e.root
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		t.Fatalf("CLI %v failed: %v\n%s", args, err, stderr.String())
	}
	return output
}

// writeModule binds a temporary application to the current library checkout.
func (e aotEnvironment) writeModule(t *testing.T, dir, module string) {
	t.Helper()
	putFixture(
		t,
		dir,
		"go.mod",
		"module "+module+"\n\ngo 1.25.0\n\n"+
			"require github.com/waterkyuu/go-intl v0.0.0\n\n"+
			"replace github.com/waterkyuu/go-intl => "+strconv.Quote(e.root)+"\n",
	)
}

// putFixture creates an application input without writing generated files into the repository.
func putFixture(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestAOT exercises CLI generation, application compilation and runtime translation for both formats.
func TestAOT(t *testing.T) {
	env := newAOTEnvironment(t)
	t.Run("GeneratedPackage", func(t *testing.T) { checkGeneratedPackage(t, env) })
	t.Run("ReadmeExamples", func(t *testing.T) { checkReadmeExamples(t, env) })
}

// checkGeneratedPackage runs Go-data and embedded-binary catalogs after deleting their source files.
func checkGeneratedPackage(t *testing.T, env aotEnvironment) {
	t.Helper()
	dir := t.TempDir()
	input := filepath.Join(dir, "locales")
	putFixture(t, input, "en/Menu.json", `{
		"hello":"Hi {name}", "empty":"", "literal":"'{quoted}'", "help":"Help",
		"items":"{n, plural, offset:1 =0 {none} one {one} other {# guests}}",
		"rich":"<b>{name}</b>", "number":"{n, number}", "date":"{d, date, short}"
	}`)
	putFixture(t, input, "fr/Menu.yaml", "hello: Bonjour {name}\n")
	putFixture(t, input, "de/Menu.json", `{"help":"Hilfe"}`)
	output := filepath.Join(dir, "locales_gen.go")
	args := []string{"compile", "-default", "en", "-layout", "namespaces", "-out", output, input}
	env.runCLI(t, args)
	args = []string{"compile", "-default", "en", "-format", "binary", "-layout", "namespaces",
		"-out", filepath.Join(dir, "locales.intl"), input}
	env.runCLI(t, args)
	args = []string{"compile", "-default", "en", "-layout", "namespaces", filepath.Join(input, "*", "*")}
	direct := env.runCLI(t, args)
	data, err := os.ReadFile(output)
	if err != nil || !bytes.Equal(data, direct) {
		t.Fatalf("directory and glob output differ: %v", err)
	}
	env.writeModule(t, dir, "example.com/aot-test")
	putFixture(t, dir, "locales_test.go", `package locales

import (
    _ "embed"
    "testing"
    "time"

    intl "github.com/waterkyuu/go-intl"
)

// compiledLocales embeds the actual CLI-generated binary catalog.
//go:embed locales.intl
var compiledLocales []byte

// TestGenerated checks both public AOT entry points without reading runtime translation files.
func TestGenerated(t *testing.T) {
    for _, load := range []func(...intl.Option) (*intl.Catalog, error){
        NewCatalog,
        func(options ...intl.Option) (*intl.Catalog, error) { return intl.LoadCompiled(compiledLocales, options...) },
    } {
        c, err := load(intl.WithDateTime())
        if err != nil { t.Fatal(err) }
        view := c.Match("fr-CA, en;q=0.5").Scope("Menu")
        if got := view.Text("hello", intl.Values{"name":"Ada"}); got != "Bonjour Ada" { t.Fatal(got) }
        if got := view.Text("items", intl.Values{"n":4}); got != "3 guests" { t.Fatal(got) }
        if got := view.Text("rich", intl.Values{
            "name":"Ada", "b":func(s string) string { return "["+s+"]" },
        }); got != "[Ada]" { t.Fatal(got) }
        if got := view.Text("number", intl.Values{"n":1234}); got != "1,234" { t.Fatal(got) }
        if got := view.Text("literal"); got != "{quoted}" { t.Fatal(got) }
        if !view.Has("empty") || view.Text("empty") != "" { t.Fatal("empty fallback") }
        if raw, ok := view.Raw("literal"); !ok || raw != "'{quoted}'" { t.Fatal(raw, ok) }
        when := time.Date(2026, 5, 4, 18, 15, 0, 0, time.UTC)
        if got := view.Text("date", intl.Values{"d":when}); got != "5/4/26" { t.Fatal(got) }
        configured, err := load(intl.WithDateTime(), intl.WithFallbacks("de"))
        if err != nil { t.Fatal(err) }
        if got := configured.Translations("fr", "Menu")("help"); got != "Hilfe" { t.Fatal(got) }
        configured, err = load(intl.WithLocaleFallbacks(map[string][]string{"fr": {"de"}}), intl.WithDateTime())
        if err != nil { t.Fatal(err) }
        if got := configured.Translations("fr", "Menu")("help"); got != "Hilfe" { t.Fatal(got) }
    }
}
`)
	executable := filepath.Join(dir, "catalog.test")
	command := exec.Command("go", "test", "-mod=mod", "-c", "-o", executable, ".")
	command.Dir = dir
	command.Env = append(os.Environ(), "GOWORK=off")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated package failed: %v\n%s", err, output)
	}
	if err := os.RemoveAll(input); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "locales.intl")); err != nil {
		t.Fatal(err)
	}
	command = exec.Command(executable, "-test.run", "^TestGenerated$")
	command.Dir = dir
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("compiled package required runtime translation files: %v\n%s", err, output)
	}
}

// checkReadmeExamples builds and runs each actual README program after removing its source JSON.
func checkReadmeExamples(t *testing.T, env aotEnvironment) {
	t.Helper()
	for _, filename := range []string{"README.md", "README.zh-CN.md"} {
		t.Run(filename, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(env.root, filename))
			if err != nil {
				t.Fatal(err)
			}
			heading := "## Ahead-of-time compilation"
			if filename == "README.zh-CN.md" {
				heading = "## AOT 预编译"
			}
			_, section, found := strings.Cut(string(data), heading)
			if !found {
				t.Fatal("AOT section is missing")
			}
			section, _, _ = strings.Cut(section, "\n## ")
			programs := []string{}
			for _, source := range readmeCodeBlocks(section, "go") {
				if strings.HasPrefix(source, "package main\n") {
					programs = append(programs, source)
				}
			}
			translations := readmeCodeBlocks(section, "json")
			if len(programs) != 2 || len(translations) != 2 {
				t.Fatal("expected two complete programs and two source catalogs")
			}
			for i, format := range []string{"go", "binary"} {
				t.Run(format, func(t *testing.T) {
					dir := t.TempDir()
					input := filepath.Join(dir, "locales")
					putFixture(t, input, "en.json", translations[0])
					putFixture(t, input, "fr.json", translations[1])
					putFixture(t, dir, "main.go", programs[i])
					env.writeModule(t, dir, "example.com/intl-demo")
					output := filepath.Join(input, "locales_gen.go")
					if format == "binary" {
						output = filepath.Join(dir, "locales.intl")
					}
					args := []string{"compile", "-default", "en", "-format", format, "-out", output, input}
					env.runCLI(t, args)
					for _, locale := range []string{"en.json", "fr.json"} {
						if err := os.Remove(filepath.Join(input, locale)); err != nil {
							t.Fatal(err)
						}
					}
					command := exec.Command("go", "run", "-mod=mod", ".")
					command.Dir = dir
					command.Env = append(os.Environ(), "GOWORK=off")
					result, err := command.CombinedOutput()
					if err != nil || string(result) != "Bonjour, Ada!\n" {
						t.Fatalf("README example returned %q, %v", result, err)
					}
				})
			}
		})
	}
}

// readmeCodeBlocks extracts fenced examples without depending on prose or Markdown headings.
func readmeCodeBlocks(text, language string) []string {
	blocks := []string{}
	for _, candidate := range strings.Split(text, "```"+language+"\n")[1:] {
		if source, _, found := strings.Cut(candidate, "\n```"); found {
			blocks = append(blocks, source)
		}
	}
	return blocks
}
