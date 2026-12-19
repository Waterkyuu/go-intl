package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// pluralRelation accepts the integer membership syntax used by CLDR 48.2.
var pluralRelation = regexp.MustCompile(
	`^([nivwftec])(?: % (10|100|1000|10000|100000|1000000))? (!?=) ([0-9]+(?:\.\.[0-9]+)?(?:,[0-9]+(?:\.\.[0-9]+)?)*)$`,
)

// relation compiles a validated operand test into Go. Plain decimals have no compact exponent.
func relation(text string) (string, error) {
	parts := pluralRelation.FindStringSubmatch(text)
	if parts == nil {
		return "", fmt.Errorf("unsupported relation %q", text)
	}
	left := parts[1]
	if left == "e" || left == "c" {
		left = "0"
	}
	if parts[2] != "" {
		left += "%" + parts[2]
	}
	terms := []string{}
	for _, item := range strings.Split(parts[4], ",") {
		low, high, span := strings.Cut(item, "..")
		for _, s := range []string{low, high} {
			if s == "" {
				continue
			}
			n, err := strconv.Atoi(s)
			if err != nil || n >= 10000000 {
				return "", fmt.Errorf("operand outside retained precision: %q", s)
			}
		}
		if span {
			terms = append(terms, "("+left+">="+low+" && "+left+"<="+high+")")
		} else {
			terms = append(terms, left+"=="+low)
		}
	}
	test := "(" + strings.Join(terms, "||") + ")"
	if parts[3] == "!=" {
		test = "!" + test
	}
	return test, nil
}

// pluralBody emits the first matching category in Unicode category order.
func pluralBody(forms map[string]string) (string, error) {
	var body strings.Builder
	if forms["pluralRule-count-other"] == "" {
		return "", fmt.Errorf("missing other rule")
	}
	for _, form := range []string{"zero", "one", "two", "few", "many"} {
		rule, _, _ := strings.Cut(forms["pluralRule-count-"+form], "@")
		if strings.TrimSpace(rule) == "" {
			continue
		}
		groups := []string{}
		for _, group := range strings.Split(strings.TrimSpace(rule), " or ") {
			terms := []string{}
			for _, atom := range strings.Split(group, " and ") {
				test, err := relation(atom)
				if err != nil {
					return "", err
				}
				terms = append(terms, test)
			}
			groups = append(groups, strings.Join(terms, " && "))
		}
		fmt.Fprintf(&body, "if %s { return %s }\n", strings.Join(groups, " || "), form)
	}
	return body.String(), nil
}

// loadRules interns equivalent cardinal and ordinal programs in the same pool.
func loadRules(license []byte, kind string, programs *pool) (map[string]int, error) {
	filename := "plurals.json"
	if kind == "ordinal" {
		filename = "ordinals.json"
	}
	var doc struct {
		// Supplemental includes a version object and the language rules.
		Supplemental map[string]json.RawMessage
	}
	err := readArchive(
		"cldr-core",
		filename,
		license,
		func(r io.Reader) error { return json.NewDecoder(r).Decode(&doc) },
	)
	if err != nil {
		return nil, err
	}
	var rules map[string]map[string]string
	if err := json.Unmarshal(doc.Supplemental["plurals-type-"+kind], &rules); err != nil {
		return nil, err
	}
	ids := map[string]int{}
	for _, tag := range slices.Sorted(maps.Keys(rules)) {
		body, err := pluralBody(rules[tag])
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", kind, tag, err)
		}
		ids[tag] = programs.add(body)
	}
	return ids, nil
}

// writePlurals resolves explicit regional parents before falling back to language rules.
func writePlurals(out *bytes.Buffer, license []byte) error {
	var programs pool
	programs.add("")
	cardinal, err := loadRules(license, "cardinal", &programs)
	if err != nil {
		return err
	}
	ordinal, err := loadRules(license, "ordinal", &programs)
	if err != nil {
		return err
	}
	var doc struct {
		// Supplemental provides inheritance overrides such as pt-AO to pt-PT.
		Supplemental struct {
			// ParentLocales separates general parents from component overrides.
			ParentLocales struct {
				// ParentLocale maps each child to its direct parent.
				ParentLocale map[string]string
			}
		}
	}
	err = readArchive(
		"cldr-core",
		"parentLocales.json",
		license,
		func(r io.Reader) error { return json.NewDecoder(r).Decode(&doc) },
	)
	if err != nil {
		return err
	}
	tags := map[string]bool{}
	for _, ids := range []map[string]int{cardinal, ordinal} {
		for child, parent := range doc.Supplemental.ParentLocales.ParentLocale {
			if id, ok := ids[parent]; ok && strings.Contains(parent, "-") {
				if _, explicit := ids[child]; !explicit {
					ids[child] = id
				}
			}
		}
		for tag := range ids {
			tags[tag] = true
		}
	}
	if len(programs.literals) > 256 {
		return fmt.Errorf("too many plural programs")
	}
	names := slices.Sorted(maps.Keys(tags))
	indexes := make([]string, len(names))
	for i, tag := range names {
		indexes[i] = fmt.Sprintf("{%d,%d}", cardinal[tag], ordinal[tag])
		names[i] = quote(tag)
	}
	writePacked(out, "pluralLocales", "string", names)
	writePacked(out, "pluralPrograms", "Rules", indexes)
	out.WriteString("\n// classify evaluates the compiled rules on plain decimal operands.\n")
	// A fractional n cannot match any integer set. The sentinel stays negative
	// after every supported modulus, so inequality also works without extra tests.
	out.WriteString("func classify(id uint8, i,v,w,f,t int) Form {\nn:=i\n if t!=0 {n=-1}\nswitch id {\n")
	for id, body := range programs.literals {
		if body != "" {
			fmt.Fprintf(out, "case %d:\n%s", id, body)
		}
	}
	out.WriteString("}\nreturn other\n}\n")
	return nil
}
