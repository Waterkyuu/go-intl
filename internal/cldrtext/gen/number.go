package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// decimalMask isolates the complete standard decimal field, excluding signs and percent symbols.
var decimalMask = regexp.MustCompile(`[#,]+0(?:\.###)?`)

// decimalPattern compiles widths and both affixes for a single signed pattern.
func decimalPattern(text string, signs map[string]string, percent bool) (string, error) {
	mask := decimalMask.FindString(text)
	integer, _, frac := strings.Cut(mask, ".")
	groups := strings.Split(integer, ",")
	if len(groups) < 2 || frac == percent || strings.Contains(text, "%") != percent {
		return "", fmt.Errorf("unsupported number pattern %q", text)
	}
	primary := len(groups[len(groups)-1])
	secondary := primary
	if len(groups) > 2 {
		secondary = len(groups[len(groups)-2])
	}
	prefix, suffix, _ := strings.Cut(text, mask)
	replace := strings.NewReplacer("-", signs["minusSign"], "%", signs["percentSign"])
	return fmt.Sprintf(
		"{%s,%s,%d,%d}",
		quote(replace.Replace(prefix)),
		quote(replace.Replace(suffix)),
		primary,
		secondary,
	), nil
}

// decimalRecord keeps decimal and percent masks independent, including negative subpatterns.
func decimalRecord(doc numberDoc, system, digits string, minimum int) (string, error) {
	var signs map[string]string
	if err := json.Unmarshal(doc.Numbers["symbols-numberSystem-"+system], &signs); err != nil {
		return "", err
	}
	patterns := make([]string, 0, 4)
	for _, kind := range []string{"decimal", "percent"} {
		var formats struct {
			// Standard supplies the signed non-compact format.
			Standard string
		}
		if err := json.Unmarshal(doc.Numbers[kind+"Formats-numberSystem-"+system], &formats); err != nil {
			return "", err
		}
		positive, negative, ok := strings.Cut(formats.Standard, ";")
		if !ok {
			negative = "-" + positive
		}
		for _, text := range []string{positive, negative} {
			pattern, err := decimalPattern(text, signs, kind == "percent")
			if err != nil {
				return "", err
			}
			patterns = append(patterns, pattern)
		}
	}
	values := []string{}
	for _, r := range digits {
		values = append(values, strconv.Itoa(int(r)))
	}
	if len(values) != 10 {
		return "", fmt.Errorf("invalid digits for %s", system)
	}
	return fmt.Sprintf("{[10]rune{%s},[4]numberPattern{%s},%s,%s,%s,%s,%d}",
		strings.Join(values, ","), strings.Join(patterns, ","), quote(signs["group"]), quote(signs["decimal"]),
		quote(signs["infinity"]), quote(signs["nan"]), minimum), nil
}
