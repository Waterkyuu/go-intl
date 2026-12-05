package intl

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"strings"

	"golang.org/x/text/language"
)

const (
	// compiledBinaryMagic distinguishes compiled catalogs from source translation files.
	compiledBinaryMagic = "GOINTL\r\n"
	// compiledBinaryVersion identifies the binary container and payload encoding.
	compiledBinaryVersion = 1
	// compiledHeaderSize includes magic, container version, payload length and SHA-256 checksum.
	compiledHeaderSize = 8 + 4 + 8 + sha256.Size
)

// compiledRepresentation identifies the message representation stored in a binary payload.
type compiledRepresentation uint8

const (
	// compiledLiteral renders Raw directly without instructions or substitutions.
	compiledLiteral compiledRepresentation = iota
	// compiledInterpolation renders ordered ordinary substitutions and a suffix.
	compiledInterpolation
	// compiledProgram renders a structured instruction stream.
	compiledProgram
)

// WriteCompiled writes a deterministic, versioned binary catalog containing compiled messages.
// The result can be loaded with LoadCompiled, read from disk or embedded with go:embed.
// Source templates are retained for Raw, but are not parsed by LoadCompiled.
func (c *Catalog) WriteCompiled(out io.Writer) error {
	data := encodeCompiledCatalog(c.compiledData())
	n, err := out.Write(data)
	if err != nil {
		return fmt.Errorf("write compiled catalog: %w", err)
	}
	if n != len(data) {
		return fmt.Errorf("write compiled catalog: %w", io.ErrShortWrite)
	}
	return nil
}

// LoadCompiled validates a binary catalog and constructs a read-only Catalog without parsing ICU.
// It checks container and instruction versions, checksum, lengths and instruction structure.
// The catalog owns its decoded strings and programs; callers may change data after this returns.
func LoadCompiled(data []byte) (*Catalog, error) {
	if len(data) < compiledHeaderSize {
		return nil, fmt.Errorf("compiled catalog header: %w", io.ErrUnexpectedEOF)
	}
	if string(data[:8]) != compiledBinaryMagic {
		return nil, fmt.Errorf("invalid compiled catalog file signature")
	}
	version := binary.LittleEndian.Uint32(data[8:12])
	if version != compiledBinaryVersion {
		return nil, fmt.Errorf("compiled file version %d is unsupported (expected %d); regenerate with this runtime",
			version, compiledBinaryVersion)
	}
	payload := data[compiledHeaderSize:]
	if binary.LittleEndian.Uint64(data[12:20]) != uint64(len(payload)) {
		return nil, fmt.Errorf("compiled catalog payload length does not match file length")
	}
	checksum := sha256.Sum256(payload)
	if !bytes.Equal(data[20:compiledHeaderSize], checksum[:]) {
		return nil, fmt.Errorf("compiled catalog checksum mismatch")
	}
	decoder := compiledDecoder{data: payload}
	catalog, err := decoder.catalog()
	if err != nil {
		return nil, fmt.Errorf("decode compiled catalog: %w", err)
	}
	return catalog, nil
}

// encodeCompiledCatalog serializes sorted compiler output without exposing a mutable wire model.
func encodeCompiledCatalog(catalog CompiledCatalog) []byte {
	e := compiledEncoder{data: make([]byte, compiledHeaderSize)}
	e.integer(uint64(catalog.Version))
	e.text(catalog.DefaultLocale)
	e.integer(uint64(len(catalog.Locales)))
	for _, locale := range catalog.Locales {
		e.text(locale.Locale)
		e.integer(uint64(len(locale.Messages)))
		for _, msg := range locale.Messages {
			e.text(msg.Key)
			e.text(msg.Raw)
			switch {
			case len(msg.Arguments) > 0:
				e.data = append(e.data, byte(compiledInterpolation))
				e.integer(uint64(len(msg.Arguments)))
				for _, arg := range msg.Arguments {
					e.text(arg.Prefix)
					e.text(arg.Key)
				}
				e.text(msg.Suffix)
			case len(msg.Code) > 0:
				e.data = append(e.data, byte(compiledProgram))
				e.integer(uint64(len(msg.Code)))
				for _, op := range msg.Code {
					e.data = append(e.data, op.Kind)
					e.text(op.Text)
					e.integer(uint64(op.End))
				}
			default:
				e.data = append(e.data, byte(compiledLiteral))
			}
		}
	}
	copy(e.data[:8], compiledBinaryMagic)
	binary.LittleEndian.PutUint32(e.data[8:12], compiledBinaryVersion)
	binary.LittleEndian.PutUint64(e.data[12:20], uint64(len(e.data)-compiledHeaderSize))
	checksum := sha256.Sum256(e.data[compiledHeaderSize:])
	copy(e.data[20:compiledHeaderSize], checksum[:])
	return e.data
}

// compiledEncoder appends length-prefixed strings and unsigned integers to a binary payload.
type compiledEncoder struct {
	// data owns the header and growing payload.
	data []byte
}

// integer appends an unsigned base-128 integer.
func (e *compiledEncoder) integer(value uint64) {
	e.data = binary.AppendUvarint(e.data, value)
}

// text preserves the exact bytes of a string, including non-UTF-8 source text.
func (e *compiledEncoder) text(value string) {
	e.integer(uint64(len(value)))
	e.data = append(e.data, value...)
}

// compiledDecoder bounds every read and collection allocation by the remaining payload.
type compiledDecoder struct {
	// data is the payload whose checksum and total length were already validated.
	data []byte
	// pos identifies the next unread byte.
	pos int
	// err preserves the first decoding error so nested reads cannot hide it.
	err error
}

// integer rejects overflowing varints and values that cannot fit the runtime's int fields.
func (d *compiledDecoder) integer() int {
	if d.err != nil {
		return 0
	}
	value, n := binary.Uvarint(d.data[d.pos:])
	if n == 0 {
		d.err = io.ErrUnexpectedEOF
		return 0
	}
	if n < 0 || value > uint64(^uint(0)>>1) {
		d.err = fmt.Errorf("integer overflow at byte %d", d.pos)
		return 0
	}
	d.pos += n
	return int(value)
}

// count checks the minimum encoded bytes per element before allocating a slice.
func (d *compiledDecoder) count(minimumBytes int) int {
	count := d.integer()
	if d.err != nil {
		return 0
	}
	if count > (len(d.data)-d.pos)/minimumBytes {
		d.err = fmt.Errorf("length exceeds remaining payload at byte %d", d.pos)
		return 0
	}
	return count
}

// text copies a checked byte range so the loaded catalog never aliases its input buffer.
func (d *compiledDecoder) text() string {
	length := d.count(1)
	if d.err != nil {
		return ""
	}
	value := string(d.data[d.pos : d.pos+length])
	d.pos += length
	return value
}

// octet reads a representation tag or instruction opcode.
func (d *compiledDecoder) octet() byte {
	if d.err != nil {
		return 0
	}
	if d.pos == len(d.data) {
		d.err = io.ErrUnexpectedEOF
		return 0
	}
	value := d.data[d.pos]
	d.pos++
	return value
}

// catalog builds owned runtime dictionaries directly, avoiding a second copy through NewCompiled.
func (d *compiledDecoder) catalog() (*Catalog, error) {
	version := d.integer()
	if d.err != nil {
		return nil, d.err
	}
	if version != compiledFormatVersion {
		return nil, fmt.Errorf("compiled instruction version %d is unsupported (expected %d); regenerate",
			version, compiledFormatVersion)
	}
	defaultLocale := d.text()
	count := d.count(2)
	if d.err != nil {
		return nil, d.err
	}
	base, err := language.Parse(defaultLocale)
	if err != nil {
		return nil, fmt.Errorf("compiled default locale %q: %w", defaultLocale, err)
	}
	locales := make([]dictionary, 0, count)
	tags := make([]language.Tag, 0, count)
	indices := make(map[language.Tag]int, count)
	for range count {
		locale, err := d.dictionary()
		if err != nil {
			return nil, err
		}
		if _, exists := indices[locale.tag]; exists {
			return nil, fmt.Errorf("duplicate compiled locale %q", locale.tag)
		}
		indices[locale.tag] = len(locales)
		tags = append(tags, locale.tag)
		locales = append(locales, locale)
	}
	if d.err != nil {
		return nil, d.err
	}
	if d.pos != len(d.data) {
		return nil, fmt.Errorf("trailing bytes in compiled payload")
	}
	if _, exists := indices[base]; !exists {
		return nil, fmt.Errorf("missing compiled default locale %q", base)
	}
	return assembleCatalog(
		base,
		locales,
		tags,
		indices,
	), nil
}

// dictionary decodes messages into their final storage and indexes full and scoped keys.
func (d *compiledDecoder) dictionary() (dictionary, error) {
	name := d.text()
	count := d.count(3)
	if d.err != nil {
		return dictionary{}, d.err
	}
	tag, err := language.Parse(name)
	if err != nil {
		return dictionary{}, fmt.Errorf("compiled locale %q: %w", name, err)
	}
	locale := newDictionary(tag)
	locale.keys = make(map[string]int, count)
	locale.programs = make([]compiledMessage, count)
	for i := range locale.programs {
		key := d.text()
		program := d.message()
		if d.err != nil {
			return dictionary{}, fmt.Errorf("compiled %s key %q: %w", tag, key, d.err)
		}
		if !validMessageKey(key) {
			return dictionary{}, fmt.Errorf("compiled %s: invalid key %q", tag, key)
		}
		if _, exists := locale.keys[key]; exists {
			return dictionary{}, fmt.Errorf("compiled %s: duplicate key %q", tag, key)
		}
		locale.keys[key] = i
		locale.programs[i] = program
		if dot := strings.LastIndexByte(key, '.'); dot >= 0 {
			namespace := key[:dot]
			if locale.namespaces[namespace] == nil {
				locale.namespaces[namespace] = make(map[string]int)
			}
			locale.namespaces[namespace][key[dot+1:]] = i
		}
	}
	return locale, nil
}

// message allocates runtime arguments and instructions once and shares NewCompiled's instruction validator.
func (d *compiledDecoder) message() compiledMessage {
	msg := compiledMessage{raw: d.text()}
	switch representation := compiledRepresentation(d.octet()); representation {
	case compiledLiteral:
	case compiledInterpolation:
		count := d.count(2)
		if count == 0 && d.err == nil {
			d.err = fmt.Errorf("interpolation has no arguments")
		}
		args := make([]interpolationArg, count)
		for i := range args {
			args[i] = interpolationArg{prefix: d.text(), key: d.text()}
		}
		msg.plain = &interpolation{args: args, suffix: d.text()}
		if d.err == nil {
			for _, arg := range args {
				if arg.key == "" {
					d.err = fmt.Errorf("empty interpolation argument")
					break
				}
			}
		}
	case compiledProgram:
		count := d.count(3)
		if count == 0 && d.err == nil {
			d.err = fmt.Errorf("program has no instructions")
		}
		msg.code = make([]instruction, count)
		for i := range msg.code {
			msg.code[i] = instruction{kind: messageOp(d.octet()), text: d.text(), end: d.integer()}
		}
		if d.err == nil {
			d.err = validateCompiledSegment(
				msg.code,
				0,
				len(msg.code),
				0,
				false,
			)
			if d.err == nil {
				compileBodyInterpolations(msg.code, 0, len(msg.code))
			}
		}
	default:
		d.err = fmt.Errorf("unknown compiled message representation %d", representation)
	}
	return msg
}
