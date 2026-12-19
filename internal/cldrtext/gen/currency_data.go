package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// currencyInfo holds the standard precision and all regional currency identifiers.
type currencyInfo struct {
	// Fractions excludes cash-only attributes, which do not affect standard display.
	Fractions map[string]struct {
		// Digits is the ISO code's CLDR display scale.
		Digits string `json:"_digits"`
		// Rounding must be zero for the current decimal rounding implementation.
		Rounding string `json:"_rounding"`
	}
	// Region includes historical and non-tender codes as well as circulating currencies.
	Region map[string][]map[string]json.RawMessage
}

// currencyDoc reads regular symbols only. Narrow symbols are a different display style.
type currencyDoc struct {
	// Numbers contains the locale's resolved currency entries.
	Numbers struct {
		// Currencies is keyed by uppercase currency code.
		Currencies map[string]struct {
			// Symbol falls back to the code when absent.
			Symbol string
		}
	}
}

// loadCurrencyInfo reads standard scales, including the DEFAULT rule.
func loadCurrencyInfo(license []byte) (currencyInfo, error) {
	var doc struct {
		// Supplemental contains non-locale-specific currency data.
		Supplemental struct {
			// CurrencyData holds the fraction and region tables.
			CurrencyData currencyInfo
		}
	}
	err := readArchive("cldr-core", "currencyData.json", license, func(r io.Reader) error {
		return json.NewDecoder(r).Decode(&doc)
	})
	return doc.Supplemental.CurrencyData, err
}

// writeUnits emits parallel code and precision tables ordered by currency code.
func (info currencyInfo) writeUnits(out *bytes.Buffer) ([]string, error) {
	seen := make(map[string]bool)
	for _, entries := range info.Region {
		for _, entry := range entries {
			for code := range entry {
				seen[code] = true
			}
		}
	}
	codes := slices.Sorted(maps.Keys(seen))
	if len(codes) == 0 || len(codes) > 1<<16 {
		return nil, errors.New("invalid currency code count")
	}
	names, digits := make([]string, len(codes)), make([]string, len(codes))
	for i, code := range codes {
		scale, ok := info.Fractions[code]
		if !ok {
			scale = info.Fractions["DEFAULT"]
		}
		n, err := strconv.ParseUint(scale.Digits, 10, 8)
		if len(code) != 3 || err != nil || scale.Rounding != "0" {
			return nil, fmt.Errorf("unsupported currency %q with fraction data %+v", code, scale)
		}
		names[i], digits[i] = quote(code), strconv.Itoa(int(n))
	}
	writePacked(out, "currencyCodes", "string", names)
	writePacked(out, "currencyDigits", "uint8", digits)
	return codes, nil
}

// symbolID reserves index zero for a code printed verbatim.
func (doc currencyDoc) symbolID(code string, labels *pool) int {
	symbol := doc.Numbers.Currencies[code].Symbol
	if symbol == "" || symbol == code {
		return 0
	}
	return labels.add(symbol)
}

// writeSymbols interns sorted per-locale exceptions to the resolved root symbols.
// A missing symbol in a locale can explicitly override a root symbol with its code.
func writeSymbols(out *bytes.Buffer, license []byte, tags []string) (map[string]int, error) {
	info, err := loadCurrencyInfo(license)
	if err != nil {
		return nil, err
	}
	codes, err := info.writeUnits(out)
	if err != nil {
		return nil, err
	}
	docs, err := loadLocales[currencyDoc]("cldr-numbers-full", "currencies.json", license)
	if err != nil {
		return nil, err
	}
	root, ok := docs["und"]
	if !ok {
		return nil, errors.New("missing root currency symbols")
	}
	var labels, rows pool
	labels.add("")
	defaults := make([]string, len(codes))
	for i, code := range codes {
		defaults[i] = strconv.Itoa(root.symbolID(code, &labels))
	}
	byTag := make(map[string]int, len(tags))
	offsets := []string{"0"}
	var pairs []string
	for _, tag := range tags {
		doc, ok := docs[tag]
		if !ok {
			return nil, fmt.Errorf("missing %s currency symbols", tag)
		}
		var row []string
		for i, code := range codes {
			id := strconv.Itoa(doc.symbolID(code, &labels))
			if id != defaults[i] {
				row = append(row, "{"+strconv.Itoa(i)+","+id+"}")
			}
		}
		idx := rows.add(strings.Join(row, ","))
		if idx == len(offsets)-1 {
			pairs = append(pairs, row...)
			offsets = append(offsets, strconv.Itoa(len(pairs)))
		}
		byTag[tag] = idx
	}
	if max(len(pairs), len(labels.literals), len(offsets)) >= 1<<16 {
		return nil, errors.New("currency symbols exceed uint16 index width")
	}
	writePacked(out, "currencyDefaults", "uint16", defaults)
	writePacked(out, "currencyExceptions", "[2]uint16", pairs)
	writePacked(out, "currencyStarts", "uint16", offsets)
	labels.writeText(out, "currencySymbol")
	return byTag, nil
}

// currencyAliases supplies short regional tags when the published locale
// includes its likely script and there is no explicit short-tag definition.
func currencyAliases(license []byte, tags []string) (map[string]string, error) {
	var doc struct {
		// Supplemental contains CLDR's tag expansion rules.
		Supplemental struct {
			// LikelySubtags maps incomplete tags to language-script-region triples.
			LikelySubtags map[string]string
		}
	}
	err := readArchive("cldr-core", "likelySubtags.json", license, func(r io.Reader) error {
		return json.NewDecoder(r).Decode(&doc)
	})
	if err != nil {
		return nil, err
	}
	likely := doc.Supplemental.LikelySubtags
	aliases := make(map[string]string)
	for _, tag := range tags {
		parts := strings.Split(tag, "-")
		if len(parts) != 3 || len(parts[1]) != 4 || len(parts[2]) > 3 {
			continue
		}
		short := parts[0] + "-" + parts[2]
		if _, exists := slices.BinarySearch(tags, short); exists {
			continue
		}
		expanded := likely[short]
		if expanded == "" {
			_, tail, _ := strings.Cut(likely[parts[0]], "-")
			script, _, _ := strings.Cut(tail, "-")
			expanded = parts[0] + "-" + script + "-" + parts[2]
		}
		if expanded == tag {
			aliases[tag] = short
		}
	}
	return aliases, nil
}
