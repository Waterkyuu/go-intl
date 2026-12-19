package intl

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
)

// BenchmarkLoadCompiled measures decoding allocations without file I/O or source compilation.
func BenchmarkLoadCompiled(b *testing.B) {
	for name, pattern := range map[string]string{
		"literal":       "Ready",
		"interpolation": "Hi {name}!",
		"complex":       "Hi {name}: {n, plural, one {# item} other {# items}}",
	} {
		b.Run(name, func(b *testing.B) {
			messages := make(map[string]string, 1024)
			for i := range 1024 {
				messages[fmt.Sprintf("screen.item%04d", i)] = pattern
			}
			catalog, err := New("en", []Source{Define("en", messages)})
			if err != nil {
				b.Fatal(err)
			}
			var out bytes.Buffer
			if err := catalog.WriteCompiled(&out); err != nil {
				b.Fatal(err)
			}
			data := out.Bytes()
			b.ReportAllocs()
			for b.Loop() {
				if _, err := LoadCompiled(data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// compiledBinaryFixture returns valid binary data covering all compiler representations.
func compiledBinaryFixture(t testing.TB) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := aotCatalog(t).WriteCompiled(&out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// TestCompiledBinaryRoundTrip checks determinism, rendering parity and ownership of input bytes.
func TestCompiledBinaryRoundTrip(t *testing.T) {
	want := aotCatalog(t)
	data := compiledBinaryFixture(t)
	for range 5 {
		if got := compiledBinaryFixture(t); !bytes.Equal(got, data) {
			t.Fatal("rebuilding identical sources changed the binary output")
		}
	}
	got, err := LoadCompiled(data, WithDateTime())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(want.compiledData(), got.compiledData()) {
		t.Fatal("binary loading changed the compiled representation")
	}
	// Caller-owned file buffers may be reused as soon as loading returns.
	clear(data)
	checkCompiledParity(t, want, got)
}

// TestCompiledBinaryCatalogValidation keeps direct decoding aligned with NewCompiled's catalog checks.
func TestCompiledBinaryCatalogValidation(t *testing.T) {
	for name, data := range map[string]CompiledCatalog{
		"invalid default": {Version: compiledFormatVersion, DefaultLocale: "@"},
		"missing default": {Version: compiledFormatVersion, DefaultLocale: "en",
			Locales: []CompiledLocale{{Locale: "fr"}}},
		"invalid locale": {Version: compiledFormatVersion, DefaultLocale: "en",
			Locales: []CompiledLocale{{Locale: "@"}}},
		"duplicate canonical locale": {Version: compiledFormatVersion, DefaultLocale: "en",
			Locales: []CompiledLocale{{Locale: "en"}, {Locale: "EN"}}},
		"duplicate key": {Version: compiledFormatVersion, DefaultLocale: "en",
			Locales: []CompiledLocale{{Locale: "en", Messages: []CompiledMessage{
				{Key: "Menu.hello", Raw: "Hello"}, {Key: "Menu.hello", Raw: "Again"},
			}}}},
	} {
		t.Run(name, func(t *testing.T) {
			if catalog, err := NewCompiled(data); catalog != nil || err == nil {
				t.Fatalf("invalid fixture returned %v, %v", catalog, err)
			}
			if catalog, err := LoadCompiled(encodeCompiledCatalog(data)); catalog != nil || err == nil {
				t.Fatalf("direct decoding accepted invalid data: %v, %v", catalog, err)
			}
		})
	}
}

// TestCompiledBinaryEncoding fixes the version-one payload layout independently of the decoder.
func TestCompiledBinaryEncoding(t *testing.T) {
	catalog, err := New("en", []Source{Define("en", map[string]string{"x": "Hi"})})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := catalog.WriteCompiled(&out); err != nil {
		t.Fatal(err)
	}
	// Version, default tag, one locale, one message, key, raw literal and representation tag.
	payload := []byte{1, 2, 'e', 'n', 1, 2, 'e', 'n', 1, 1, 'x', 2, 'H', 'i', 0}
	if !bytes.Equal(out.Bytes(), binaryPayloadFixture(payload)) {
		t.Fatal("version-one binary layout changed")
	}
	loaded, err := LoadCompiled(binaryPayloadFixture(payload))
	if err != nil || loaded.Translations("en")("x") != "Hi" {
		t.Fatalf("could not load fixed version-one data: %v", err)
	}
}

// TestCompiledBinaryEnvelope rejects bad signatures, incompatible versions and damaged files.
func TestCompiledBinaryEnvelope(t *testing.T) {
	valid := compiledBinaryFixture(t)
	for name, mutate := range map[string]func([]byte) []byte{
		"empty":        func([]byte) []byte { return []byte{} },
		"short header": func(data []byte) []byte { return data[:compiledHeaderSize-1] },
		"signature": func(data []byte) []byte {
			data[0] ^= 0xff
			return data
		},
		"container version": func(data []byte) []byte {
			binary.LittleEndian.PutUint32(data[8:12], compiledBinaryVersion+1)
			return data
		},
		"instruction version": func(data []byte) []byte {
			data[compiledHeaderSize] = compiledFormatVersion + 1
			return binaryPayloadFixture(data[compiledHeaderSize:])
		},
		"length": func(data []byte) []byte {
			binary.LittleEndian.PutUint64(data[12:20], ^uint64(0))
			return data
		},
		"checksum": func(data []byte) []byte {
			data[len(data)-1] ^= 1
			return data
		},
		"truncated": func(data []byte) []byte { return data[:len(data)-1] },
		"appended":  func(data []byte) []byte { return append(data, 0) },
		"trailing payload": func(data []byte) []byte {
			return binaryPayloadFixture(append(data[compiledHeaderSize:], 0))
		},
	} {
		t.Run(name, func(t *testing.T) {
			if c, err := LoadCompiled(mutate(bytes.Clone(valid)), WithDateTime()); c != nil || err == nil {
				t.Fatalf("damaged data returned %v, %v", c, err)
			}
		})
	}
	if _, err := LoadCompiled([]byte{}); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncation lost its error identity: %v", err)
	}
	for end := compiledHeaderSize; end < len(valid); end++ {
		// Repair the envelope to exercise every internal truncation boundary.
		data := binaryPayloadFixture(valid[compiledHeaderSize:end])
		if c, err := LoadCompiled(data, WithDateTime()); c != nil || err == nil {
			t.Fatalf("accepted payload truncated at %d", end)
		}
	}
}

// binaryPayloadFixture wraps arbitrary payload bytes in an otherwise valid container.
func binaryPayloadFixture(payload []byte) []byte {
	data := make([]byte, compiledHeaderSize, compiledHeaderSize+len(payload))
	copy(data[:8], compiledBinaryMagic)
	binary.LittleEndian.PutUint32(data[8:12], compiledBinaryVersion)
	binary.LittleEndian.PutUint64(data[12:20], uint64(len(payload)))
	checksum := sha256.Sum256(payload)
	copy(data[20:compiledHeaderSize], checksum[:])
	return append(data, payload...)
}

// TestCompiledBinaryPayload rejects bounded but malformed lengths, tags and instructions.
func TestCompiledBinaryPayload(t *testing.T) {
	// The prefix declares one English message named x with an empty original pattern.
	prefix := []byte{compiledFormatVersion, 2, 'e', 'n', 1, 2, 'e', 'n', 1, 1, 'x', 0}
	for name, payload := range map[string][]byte{
		"varint overflow":                   bytes.Repeat([]byte{0xff}, 11),
		"unterminated varint":               {0x80},
		"string outside payload":            {compiledFormatVersion, 127},
		"locale count outside payload":      {compiledFormatVersion, 2, 'e', 'n', 127},
		"message count outside payload":     {compiledFormatVersion, 2, 'e', 'n', 1, 2, 'e', 'n', 127},
		"unknown representation":            append(bytes.Clone(prefix), 255),
		"empty interpolation":               append(bytes.Clone(prefix), byte(compiledInterpolation), 0, 0),
		"empty program":                     append(bytes.Clone(prefix), byte(compiledProgram), 0),
		"argument count outside payload":    append(bytes.Clone(prefix), byte(compiledInterpolation), 127),
		"instruction count outside payload": append(bytes.Clone(prefix), byte(compiledProgram), 127),
		"instruction integer overflow": append(append(bytes.Clone(prefix), byte(compiledProgram),
			1, byte(opDate), 1, 'd'), binary.AppendUvarint([]byte{}, ^uint64(0))...),
	} {
		t.Run(name, func(t *testing.T) {
			if c, err := LoadCompiled(binaryPayloadFixture(payload)); c != nil || err == nil {
				t.Fatalf("malformed payload returned %v, %v", c, err)
			}
		})
	}
	for name, msg := range map[string]CompiledMessage{
		"key":            {Key: "bad..key"},
		"argument":       {Key: "x", Arguments: []CompiledArgument{{}}},
		"unknown opcode": {Key: "x", Code: []CompiledInstruction{{Kind: 255, Text: "n"}}},
		"boundary":       {Key: "x", Code: []CompiledInstruction{{Kind: uint8(opTag), Text: "b", End: 2}}},
		"date style":     {Key: "x", Code: []CompiledInstruction{{Kind: uint8(opDate), Text: "d", End: 99}}},
	} {
		t.Run(name, func(t *testing.T) {
			data := CompiledCatalog{Version: compiledFormatVersion, DefaultLocale: "en",
				Locales: []CompiledLocale{{Locale: "en", Messages: []CompiledMessage{msg}}}}
			if c, err := LoadCompiled(encodeCompiledCatalog(data)); c != nil || err == nil {
				t.Fatalf("invalid compiled instructions returned %v, %v", c, err)
			}
		})
	}
}

// TestCompiledBinaryPreservesBytes checks that source text is neither reparsed nor normalized.
func TestCompiledBinaryPreservesBytes(t *testing.T) {
	data := CompiledCatalog{Version: compiledFormatVersion, DefaultLocale: "en", Locales: []CompiledLocale{
		{Locale: "en", Messages: []CompiledMessage{
			{Key: "x", Raw: "{invalid ICU\xff", Code: []CompiledInstruction{{Kind: uint8(opText), Text: "\x00\xff"}}},
		}},
	}}
	c, err := LoadCompiled(encodeCompiledCatalog(data))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Translations("en")("x"); got != "\x00\xff" {
		t.Fatalf("decoded literal bytes changed: %q", got)
	}
	if raw, ok := c.Locale("en").Raw("x"); !ok || raw != "{invalid ICU\xff" {
		t.Fatal("original pattern was not preserved")
	}
}

// binaryShortWriter simulates an output stream accepting only part of the catalog.
type binaryShortWriter struct{}

// Write accepts one fewer byte than supplied without returning an explicit error.
func (binaryShortWriter) Write(data []byte) (int, error) { return len(data) - 1, nil }

// TestCompiledBinaryWriteErrors preserves output errors and detects short writes.
func TestCompiledBinaryWriteErrors(t *testing.T) {
	c := aotCatalog(t)
	if err := c.WriteCompiled(aotFailWriter{}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer error lost its cause: %v", err)
	}
	if err := c.WriteCompiled(binaryShortWriter{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write was not reported: %v", err)
	}
}

// TestCompiledBinaryVersionDiagnostics makes incompatible containers and programs actionable.
func TestCompiledBinaryVersionDiagnostics(t *testing.T) {
	data := compiledBinaryFixture(t)
	binary.LittleEndian.PutUint32(data[8:12], compiledBinaryVersion+1)
	if _, err := LoadCompiled(data); err == nil || !strings.Contains(err.Error(), "regenerate") {
		t.Fatalf("missing container version guidance: %v", err)
	}
	data = compiledBinaryFixture(t)
	data[compiledHeaderSize] = compiledFormatVersion + 1
	if _, err := LoadCompiled(
		binaryPayloadFixture(data[compiledHeaderSize:]),
	); err == nil ||
		!strings.Contains(err.Error(), "regenerate") {
		t.Fatalf("missing instruction version guidance: %v", err)
	}
}

// FuzzLoadCompiled checks both arbitrary containers and checksummed arbitrary payloads for safe rejection.
func FuzzLoadCompiled(f *testing.F) {
	valid := compiledBinaryFixture(f)
	f.Add(valid)
	f.Add(valid[compiledHeaderSize:])
	f.Add([]byte{compiledFormatVersion, 127})
	f.Add(bytes.Repeat([]byte{0xff}, 11))
	// Decoded offsets reach the renderer without passing through the source parser.
	offset := CompiledCatalog{Version: compiledFormatVersion, DefaultLocale: "en", Locales: []CompiledLocale{
		{Locale: "en", Messages: []CompiledMessage{{Key: "x", Code: []CompiledInstruction{
			{Kind: uint8(opPlural), Text: "n", End: 4}, {Kind: uint8(opOffset), Text: "08"},
			{Kind: uint8(opCase), Text: "other", End: 4}, {Kind: uint8(opPound)},
		}}}},
	}}
	f.Add(encodeCompiledCatalog(offset))
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 1<<20 {
			return
		}
		for _, data := range [][]byte{input, binaryPayloadFixture(input)} {
			catalog, err := LoadCompiled(data, WithDateTime())
			if err != nil {
				continue
			}
			var encoded bytes.Buffer
			if err := catalog.WriteCompiled(&encoded); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadCompiled(encoded.Bytes(), WithDateTime()); err != nil {
				t.Fatalf("valid data could not be reloaded: %v", err)
			}
			values := Values{"n": 7, "name": "Ada", "s": "other", "b": func(text string) string { return text }}
			for i := range catalog.locales {
				d := &catalog.locales[i]
				for j := range d.programs {
					_, _ = d.programs[j].render(d, values)
				}
			}
		}
	})
}
