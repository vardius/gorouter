package tree

import "regexp/syntax"

// class matches a whole segment made of one ASCII character class repeated min to max times,
// which is what most regexp params are ([0-9]+, \d{4}, [a-z]*). A byte loop beats the regexp engine for those.
type class struct {
	bits     [2]uint64 // the ASCII bytes in the class
	min, max int       // repeat counts; max is -1 when unbounded
}

// newClass returns the class matcher for expr, or nil when expr is anything else.
func newClass(expr string) *class {
	re, err := syntax.Parse(expr, syntax.Perl)
	if err != nil {
		return nil
	}

	c := &class{min: 1, max: 1}
	switch re.Op {
	case syntax.OpPlus:
		c.min, c.max = 1, -1
	case syntax.OpStar:
		c.min, c.max = 0, -1
	case syntax.OpQuest:
		c.min, c.max = 0, 1
	case syntax.OpRepeat:
		c.min, c.max = re.Min, re.Max
	}
	if c.min != 1 || c.max != 1 || re.Op != syntax.OpCharClass {
		if len(re.Sub) != 1 {
			return nil
		}
		re = re.Sub[0]
	}

	if re.Op != syntax.OpCharClass {
		return nil
	}
	for i := 0; i+1 < len(re.Rune); i += 2 {
		lo, hi := re.Rune[i], re.Rune[i+1]
		if hi >= 128 {
			return nil // non-ASCII or negated: leave it to the regexp
		}
		for r := lo; r <= hi; r++ {
			c.bits[r>>6] |= 1 << (r & 63)
		}
	}

	return c
}

// match reports whether s, with no empty-segment case to worry about, is made of the class alone.
func (c *class) match(s string) bool {
	if len(s) < c.min || c.max >= 0 && len(s) > c.max {
		return false
	}
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b >= 128 || c.bits[b>>6]>>(b&63)&1 == 0 {
			return false
		}
	}

	return true
}
