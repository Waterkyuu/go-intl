package intl

import (
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/text/language"
)

// compiledFormatVersion changes whenever generated data needs a different runtime interpretation.
const compiledFormatVersion = 1

// CompiledCatalog is the versioned compiler output accepted by NewCompiled.
// Its representation is generator-owned; regenerate it when the runtime rejects its version.
type CompiledCatalog struct {
	// Version identifies the instruction and interpolation schema.
	Version int
	// DefaultLocale selects the application fallback.
	DefaultLocale string
	// Locales preserves language matching priority for equally specific tags.
	Locales []CompiledLocale
}

// CompiledLocale contains the messages explicitly defined in one language.
type CompiledLocale struct {
	// Locale is the BCP 47 language tag used for rendering these messages.
	Locale string
	// Messages contains unique full keys in this language.
	Messages []CompiledMessage
}

// CompiledMessage stores the original pattern and exactly one rendering representation.
type CompiledMessage struct {
	// Key is the full dotted message path.
	Key string
	// Raw preserves the author-provided pattern and supplies text for literal messages.
	Raw string
	// Code holds a complex program, or decoded text for an escaped literal.
	Code []CompiledInstruction
	// Arguments holds ordinary substitutions in evaluation order when Code is empty.
	Arguments []CompiledArgument
	// Suffix follows the last ordinary substitution and is empty when Arguments is empty.
	Suffix string
}

// CompiledInstruction is a versioned operation emitted by the message compiler.
type CompiledInstruction struct {
	// Kind is the format-version-specific opcode; applications should not assign it manually.
	Kind uint8
	// Text holds literal text, an argument name, a selector or a plural offset.
	Text string
	// End holds an exclusive instruction boundary or the date/time style index.
	End int
}

// CompiledArgument pairs an ordinary substitution with its preceding decoded literal.
type CompiledArgument struct {
	// Prefix is emitted immediately before the value.
	Prefix string
	// Key names the value to read for this occurrence.
	Key string
}

// NewCompiled validates and snapshots generated data without parsing source files or ICU patterns.
// The returned catalog has the same lookup, fallback and rendering behavior as New.
// Callers may reuse or change the input after this function returns.
func NewCompiled(data CompiledCatalog) (*Catalog, error) {
	if data.Version != compiledFormatVersion {
		return nil, fmt.Errorf("compiled catalog version %d is unsupported (expected %d); regenerate with this runtime",
			data.Version, compiledFormatVersion)
	}
	base, err := language.Parse(data.DefaultLocale)
	if err != nil {
		return nil, fmt.Errorf("compiled default locale %q: %w", data.DefaultLocale, err)
	}
	locales := make([]dictionary, 0, len(data.Locales))
	tags := make([]language.Tag, 0, len(data.Locales))
	indices := make(map[language.Tag]int, len(data.Locales))
	for _, locale := range data.Locales {
		tag, err := language.Parse(locale.Locale)
		if err != nil {
			return nil, fmt.Errorf("compiled locale %q: %w", locale.Locale, err)
		}
		if _, exists := indices[tag]; exists {
			return nil, fmt.Errorf("duplicate compiled locale %q", tag)
		}
		indices[tag] = len(locales)
		tags = append(tags, tag)
		d := newDictionary(tag)
		d.keys = make(map[string]int, len(locale.Messages))
		d.programs = make([]compiledMessage, 0, len(locale.Messages))
		for _, msg := range locale.Messages {
			if !validMessageKey(msg.Key) {
				return nil, fmt.Errorf("compiled %s: invalid key %q", tag, msg.Key)
			}
			if _, exists := d.keys[msg.Key]; exists {
				return nil, fmt.Errorf("compiled %s: duplicate key %q", tag, msg.Key)
			}
			program, err := restoreMessage(msg)
			if err != nil {
				return nil, fmt.Errorf("compiled %s key %q: %w", tag, msg.Key, err)
			}
			idx := len(d.programs)
			d.keys[msg.Key] = idx
			d.programs = append(d.programs, program)
			if dot := strings.LastIndexByte(msg.Key, '.'); dot >= 0 {
				ns := msg.Key[:dot]
				if d.namespaces[ns] == nil {
					d.namespaces[ns] = make(map[string]int)
				}
				d.namespaces[ns][msg.Key[dot+1:]] = idx
			}
		}
		locales = append(locales, d)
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

// restoreMessage copies a generated program so its caller cannot mutate the published catalog.
func restoreMessage(msg CompiledMessage) (compiledMessage, error) {
	if len(msg.Arguments) > 0 && len(msg.Code) > 0 {
		return compiledMessage{}, fmt.Errorf("conflicting rendering representations")
	}
	if len(msg.Arguments) == 0 && msg.Suffix != "" {
		return compiledMessage{}, fmt.Errorf("interpolation suffix without arguments")
	}
	program := compiledMessage{raw: msg.Raw}
	if len(msg.Arguments) > 0 {
		args := make([]interpolationArg, len(msg.Arguments))
		for i, arg := range msg.Arguments {
			if arg.Key == "" {
				return compiledMessage{}, fmt.Errorf("empty interpolation argument")
			}
			args[i] = interpolationArg{prefix: arg.Prefix, key: arg.Key}
		}
		program.plain = &interpolation{args: args, suffix: msg.Suffix}
		return program, nil
	}
	if len(msg.Code) == 0 {
		return program, nil
	}
	program.code = make([]instruction, len(msg.Code))
	for i, op := range msg.Code {
		program.code[i] = instruction{kind: messageOp(op.Kind), text: op.Text, end: op.End}
	}
	if err := validateCompiledSegment(
		program.code,
		0,
		len(program.code),
		0,
		false,
	); err != nil {
		return compiledMessage{}, err
	}
	compileBodyInterpolations(program.code, 0, len(program.code))
	return program, nil
}

// validateCompiledSegment enforces forward-only jumps within a body, retaining absolute indices.
func validateCompiledSegment(
	code []instruction,
	start int,
	end int,
	depth int,
	plural bool,
) error {
	if depth > maxMessageDepth {
		return fmt.Errorf("nesting exceeds %d levels", maxMessageDepth)
	}
	for i := start; i < end; i++ {
		op := code[i]
		needsArgument := op.kind != opText && op.kind != opPound
		if needsArgument && op.text == "" {
			return fmt.Errorf("instruction %d has empty argument", i)
		}
		switch op.kind {
		case opText, opValue, opNumber, opInteger, opPercent:
			if op.end != 0 {
				return fmt.Errorf("instruction %d has unexpected boundary", i)
			}
		case opPound:
			if !plural || op.text != "" || op.end != 0 {
				return fmt.Errorf("invalid pound instruction %d", i)
			}
		case opDate, opTime:
			if op.end < 0 || op.end >= len(dateStyles) {
				return fmt.Errorf("instruction %d has invalid date/time style", i)
			}
		case opTag, opSelect, opPlural, opOrdinal:
			if op.end <= i || op.end > end {
				return fmt.Errorf("instruction %d has invalid boundary %d", i, op.end)
			}
			var err error
			if op.kind == opTag {
				err = validateCompiledSegment(
					code,
					i+1,
					op.end,
					depth+1,
					plural,
				)
			} else {
				err = validateCompiledCases(code, i, depth)
			}
			if err != nil {
				return err
			}
			i = op.end - 1
		default:
			return fmt.Errorf("unexpected opcode %d at instruction %d", op.kind, i)
		}
	}
	return nil
}

// validateCompiledCases checks selector uniqueness, required fallback and optional plural offset.
func validateCompiledCases(code []instruction, index, depth int) error {
	op := code[index]
	plural := op.kind != opSelect
	start := index + 1
	if start < op.end && code[start].kind == opOffset {
		offset := code[start]
		if _, err := strconv.ParseUint(offset.text, 10, 63); err != nil || !plural || offset.end != 0 {
			return fmt.Errorf("instruction %d has invalid plural offset", start)
		}
		start++
	}
	seen := make(map[string]bool)
	for i := start; i < op.end; i = code[i].end {
		branch := code[i]
		invalid := branch.kind != opCase || branch.text == "" || branch.end <= i || branch.end > op.end
		if invalid {
			return fmt.Errorf("instruction %d has invalid case boundary or selector", i)
		}
		if plural {
			label, err := normalizeSelector(branch.text)
			if err != nil || label != branch.text {
				return fmt.Errorf("instruction %d has invalid plural selector", i)
			}
		}
		if seen[branch.text] {
			return fmt.Errorf("duplicate selector %q", branch.text)
		}
		seen[branch.text] = true
		if err := validateCompiledSegment(
			code,
			i+1,
			branch.end,
			depth+1,
			plural,
		); err != nil {
			return err
		}
	}
	if !seen["other"] {
		return fmt.Errorf("instruction %d is missing other alternative", index)
	}
	return nil
}
