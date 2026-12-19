package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// moneyReference holds resolved CLDR data for the default numbering system.
type moneyReference struct {
	// units maps codes to the published standard symbols.
	units object
	// formats contains the standard and alphabetic-symbol patterns.
	formats object
	// signs supplies localized separators and signs.
	signs object
	// digits maps ASCII digit positions to the locale's default digits.
	digits []rune
}

// moneyLocale reads published JSON directly, independently of generated runtime rows.
func moneyLocale(tag string, systems any) moneyReference {
	base := "main/" + tag + "/"
	numbers := field(document(base+"numbers"), "main", tag, "numbers")
	system := field(numbers, "defaultNumberingSystem").(string)
	return moneyReference{
		units:   field(document(base+"currencies"), "main", tag, "numbers", "currencies").(object),
		formats: field(numbers, "currencyFormats-numberSystem-"+system).(object),
		signs:   field(numbers, "symbols-numberSystem-"+system).(object),
		digits:  []rune(field(systems, system, "_digits").(string)),
	}
}

// moneyMask recognizes the decimal field in the pinned standard currency patterns.
var moneyMask = regexp.MustCompile(`[#,0]+\.00`)

// magnitude uses fixed decimal answers for 1234567.875 at every published scale.
// Each supported grouping mask has an explicit split, independent of the runtime loop.
func (m moneyReference) magnitude(mask, scale string) string {
	whole, fraction := "1234567", ""
	switch scale {
	case "0":
		whole = "1234568"
	case "2":
		fraction = "88"
	case "3":
		fraction = "875"
	case "4":
		fraction = "8750"
	default:
		log.Fatal("review currency scale ", scale)
	}
	group := optionalName(m.signs, "currencyGroup")
	if group == "" {
		group = field(m.signs, "group").(string)
	}
	decimal := optionalName(m.signs, "currencyDecimal")
	if decimal == "" {
		decimal = field(m.signs, "decimal").(string)
	}
	var parts []string
	switch mask {
	case "#,##0.00":
		parts = []string{whole[:1], whole[1:4], whole[4:]}
	case "#,##,##0.00":
		parts = []string{whole[:2], whole[2:4], whole[4:]}
	case "#,#0.00":
		parts = []string{whole[:1], whole[1:3], whole[3:5], whole[5:]}
	default:
		log.Fatal("review currency pattern ", mask)
	}
	value := strings.Join(parts, group)
	if fraction != "" {
		value += decimal + fraction
	}
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return m.digits[r-'0']
		}
		return r
	}, value)
}

// moneyPair produces both signed answers. The {code} marker compresses runs
// of identical answers that use the currency identifier as their symbol.
func (m moneyReference) moneyPair(code, scale string) [2]string {
	symbol := optionalName(m.units, code, "symbol")
	if symbol == "" {
		symbol = code
	}
	pattern := field(m.formats, "standard").(string)
	edge := []rune(symbol)[0]
	if strings.Index(pattern, "¤") < strings.Index(pattern, "#") {
		base := []rune(strings.TrimRightFunc(symbol, unicode.IsMark))
		edge = base[len(base)-1]
	}
	if alt := optionalName(m.formats, "standard-alphaNextToNumber"); alt != "" && unicode.IsLetter(edge) {
		pattern = alt
	}
	if symbol == code {
		symbol = "{code}"
	}
	positive, negative, ok := strings.Cut(pattern, ";")
	if !ok {
		negative = "-" + positive
	}
	pair := [2]string{positive, negative}
	for i, p := range pair {
		mask := moneyMask.FindString(p)
		p = strings.ReplaceAll(p, "-", field(m.signs, "minusSign").(string))
		p = strings.Replace(p, mask, m.magnitude(mask, scale), 1)
		pair[i] = strings.Replace(p, "¤", symbol, 1)
	}
	return pair
}

// currencyScales collects all codes including past regional entries and
// verifies the number of distinct open-ended tender codes separately.
func currencyScales() map[string]string {
	data := field(document("supplemental/currencyData"), "supplemental", "currencyData")
	fractions := field(data, "fractions").(object)
	scales := map[string]string{}
	tender := map[string]bool{}
	for _, entries := range field(data, "region").(object) {
		for _, entry := range entries.([]any) {
			for code, attrs := range entry.(object) {
				if optionalName(attrs, "_to") == "" && optionalName(attrs, "_tender") != "false" {
					tender[code] = true
				}
				rule := fractions[code]
				if rule == nil {
					rule = fractions["DEFAULT"]
				}
				if field(rule, "_rounding") != "0" {
					log.Fatal("review rounding increment for ", code)
				}
				scales[code] = field(rule, "_digits").(string)
			}
		}
	}
	if len(scales) != 308 || len(tender) != 153 {
		log.Fatalf("review currency coverage: %d codes, %d open-ended tender codes", len(scales), len(tender))
	}
	return scales
}

// moneyRows groups identical answers by code and then locale in first-seen order.
func moneyRows(systems any) [][]string {
	scales := currencyScales()
	codes := slices.Sorted(maps.Keys(scales))
	rows := [][]string{{"locales", "codes", "positive", "negative"}}
	index := map[[3]string]int{}
	for _, value := range field(document("availableLocales"), "availableLocales", "full").([]any) {
		tag := value.(string)
		m := moneyLocale(tag, systems)
		var order [][2]string
		groups := map[[2]string][]string{}
		for _, code := range codes {
			pair := m.moneyPair(code, scales[code])
			if groups[pair] == nil {
				order = append(order, pair)
			}
			groups[pair] = append(groups[pair], code)
		}
		for _, pair := range order {
			key := [3]string{strings.Join(groups[pair], " "), pair[0], pair[1]}
			if i := index[key]; i != 0 {
				rows[i][0] += " " + tag
				continue
			}
			index[key] = len(rows)
			rows = append(rows, []string{tag, key[0], key[1], key[2]})
		}
	}
	return rows
}

// verifyMoney compares the frozen CSV with a fresh independent rendering.
func verifyMoney(systems any) {
	rows := moneyRows(systems)
	for i, row := range records("currency.csv", len(rows)-1) {
		if !slices.Equal(row, rows[i+1]) {
			log.Fatalf("currency.csv row %d differs from CLDR, expected %q", i+2, rows[i+1])
		}
	}
	fmt.Println("Verified 471,856 signed currency answers for 766 locales and 308 codes.")
}

// printMoney writes a review candidate to stdout without modifying any fixture.
func printMoney(systems any) {
	if err := csv.NewWriter(os.Stdout).WriteAll(moneyRows(systems)); err != nil {
		log.Fatal(err)
	}
}
