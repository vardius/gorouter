package tree

import (
	"fmt"
	"slices"
	"testing"
)

// TestLookupWideNode holds nodes with more static children than wideStatics to the reference matcher.
// They are matched through a first-byte table, which the short route lists of the other tests never build.
func TestLookupWideNode(t *testing.T) {
	t.Parallel()

	// Each base gets the same children, so the root is wide and leads to a wide node (/wide),
	// and a narrow chain (/api/v1) leads to another one.
	bases := []string{"", "/wide", "/api/v1"}

	var patterns []string
	for _, base := range bases {
		for i := range 3 * wideStatics {
			patterns = append(patterns,
				fmt.Sprintf("%s/item-%02d", base, i),         // many children sharing a first byte
				fmt.Sprintf("%s/%c%d/below", base, 'A'+i, i), // and many with one of their own
			)
		}
		patterns = append(patterns,
			base+"/item",     // a prefix of its siblings
			base+"/item-01x", // and one a sibling is a prefix of
			base+"/item-02/deep/er",
			base+"/A0/{id:[0-9]+}",
			base+"/B1/below/{rest}",
		)
	}

	// The table is only used while the node has no param children: adding one must go back to the scan.
	for _, extra := range []string{"", "/wide/{id:[0-9]+}", "/wide/{any}", "/{any}/below"} {
		var tr Tree[int]
		var routes []refRoute

		add := func(pattern string, prefix bool) {
			i := len(routes)
			if !registers(&tr, pattern, prefix, i) {
				t.Fatalf("%q was not registered", pattern)
			}
			routes = append(routes, refRoute{index: i, segments: mustParse(pattern), prefix: prefix})
		}
		for _, pattern := range patterns {
			add(pattern, false)
		}
		for _, base := range bases {
			add(base+"/mounted", true)
		}
		if extra != "" {
			add(extra, false)
		}

		var paths []string
		for _, base := range bases {
			for _, tail := range []string{
				"", "/",
				"/item", "/item/", "/item-", "/item-0", "/item-00", "/item-00/", "/item-000", "/item-23", "/item-24",
				"/item-01x", "/item-01x/", "/item-01xy", "/item-02/deep", "/item-02/deep/er", "/item-02/deep/er/x",
				"/A0", "/A0/below", "/A0/below/", "/A0/below/x", "/A0/42", "/A0/x", "/A", "/A00",
				"/B1/below/tail", "/B1/below", "/X23/below", "/X2/below",
				"/mounted", "/mounted/", "/mounted/any/thing", "/mountedx", "/mount",
				"/42", "/42/below", "/nope", "/nope/below", "//item-00", "/item-00//", "/\x00", "/\xff",
			} {
				paths = append(paths, base+tail)
			}
		}

		values := make([]string, max(tr.MaxParams(), 1))
		for _, path := range paths {
			wantIndex, wantValues := refLookup(routes, path)

			gotIndex, gotValues := -1, []string(nil)
			if r := tr.Lookup("GET", path, values); r != nil {
				gotIndex, gotValues = r.Handler, slices.Clone(values[:len(r.Params)])
			}

			if gotIndex != wantIndex || !slices.Equal(gotValues, wantValues) {
				t.Errorf("with %q: Lookup(%q) = route %d %q, reference says route %d %q",
					extra, path, gotIndex, gotValues, wantIndex, wantValues)
			}
		}
	}
}
