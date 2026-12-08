package tree

import (
	"regexp"
	"strings"
	"testing"
)

// TestClass holds the byte-class matcher to the regexp it stands in for,
// and pins which expressions get one: anything else must stay with the regexp engine.
func TestClass(t *testing.T) {
	t.Parallel()

	// Every string up to four bytes from an alphabet that straddles the classes below, plus a few long and odd ones.
	inputs := []string{
		"", "1234", "12345", "2026", "abcdef", "ABCDEF", "a1B2_c-3", "deadbeef", "deadbeefs", "a b", "a.b", "a/b",
		"é", "1é", "日本", "K", // the Kelvin sign, which (?i)k matches
		strings.Repeat("9", 300), strings.Repeat("a", 300) + "!",
	}
	alphabet := []string{"0", "9", "a", "f", "g", "k", "Z", "_", "-", " ", "\x00", "\x7f", "\x80", "\xff"}
	level := []string{""}
	for range 4 {
		var next []string
		for _, s := range level {
			for _, a := range alphabet {
				next = append(next, s+a)
			}
		}
		inputs = append(inputs, next...)
		level = next
	}

	tests := []struct {
		expr string
		fast bool
	}{
		{`[0-9]+`, true},
		{`\d+`, true},
		{`\d{4}`, true},
		{`[0-9]{2,}`, true},
		{`[0-9]{1,3}`, true},
		{`[0-9]{0}`, true},
		{`[0-9]`, true},
		{`([0-9])`, true},
		{`[a-z]*`, true},
		{`[a-z]?`, true},
		{`[a-z]+?`, true},
		{`[a-zA-Z0-9_-]+`, true},
		{`\w+`, true},
		{`[[:alpha:]]+`, true},
		{`[0-9a-f]{8}`, true},
		{`(?i)[a-f]+`, true},
		{`[\x00-\x7f]+`, true},

		{`(?i)[a-k]+`, false}, // folds to the Kelvin sign, outside ASCII
		{`[^/]+`, false},
		{`[^0-9]+`, false},
		{`\D+`, false},
		{`.+`, false},
		{`[а-я]+`, false},
		{`\pL+`, false},
		{`red|green`, false},
		{`v[0-9]+`, false},
		{`[0-9]+-[0-9]+`, false},
		{`([0-9]+)`, false},
		{`(?:[0-9]{2})+`, false},
		{`abc`, false},
		{`a`, false},
	}
	for _, tt := range tests {
		c := newClass(tt.expr)
		if (c != nil) != tt.fast {
			t.Errorf("newClass(%q): got a matcher = %t, want %t", tt.expr, c != nil, tt.fast)
		}
		if c == nil {
			continue
		}

		re := regexp.MustCompile("^(?:" + tt.expr + ")$") // as parseSegment compiles it
		for _, s := range inputs {
			if got, want := c.match(s), re.MatchString(s); got != want {
				t.Errorf("newClass(%q).match(%q) = %t, the regexp says %t", tt.expr, s, got, want)
			}
		}
	}
}
