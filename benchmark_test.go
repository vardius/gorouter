package gorouter_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/vardius/gorouter/v5"
	"github.com/vardius/gorouter/v5/internal/benchdata"
)

// serveLoop serves the request repeatedly. Each run gets a fresh copy of it, as a server would,
// so param values set on one run don't make the next one cheaper.
func serveLoop(b *testing.B, h http.Handler, method, target string) {
	w := &discardWriter{header: http.Header{}}
	template := httptest.NewRequest(method, target, nil)
	req := new(http.Request)

	b.ReportAllocs()
	for b.Loop() {
		*req = *template
		h.ServeHTTP(w, req)
	}
}

// repeat joins n copies of segment into a path.
func repeat(segment string, n int) string {
	return strings.Repeat("/"+segment, n)
}

func BenchmarkStatic(b *testing.B) {
	for _, n := range []int{1, 5, 20} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			r := gorouter.New()
			r.GET(repeat("static", n), noop)
			serveLoop(b, r, "GET", repeat("static", n))
		})
	}
}

func BenchmarkParam(b *testing.B) {
	for _, n := range []int{1, 5, 20} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var pattern strings.Builder
			for i := range n {
				pattern.WriteString("/{p" + strconv.Itoa(i) + "}")
			}
			r := gorouter.New()
			r.GET(pattern.String(), noop)
			serveLoop(b, r, "GET", repeat("value", n))
		})
	}
}

func BenchmarkRegexp(b *testing.B) {
	for _, n := range []int{1, 5} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var pattern strings.Builder
			for i := range n {
				pattern.WriteString("/{p" + strconv.Itoa(i) + ":[a-z]+}")
			}
			r := gorouter.New()
			r.GET(pattern.String(), noop)
			serveLoop(b, r, "GET", repeat("value", n))
		})
	}
}

// BenchmarkLongSegment serves three literal segments of n bytes each. The route's siblings differ from it
// only in each segment's last byte, so nothing but a whole-segment comparison tells them apart.
func BenchmarkLongSegment(b *testing.B) {
	for _, n := range []int{32, 256} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			stem := strings.Repeat("s", n-1)
			r := gorouter.New()
			for _, last := range []string{"a", "b", "c"} {
				r.GET(repeat(stem+last, 3), noop)
			}
			serveLoop(b, r, "GET", repeat(stem+"b", 3))
		})
	}
}

// BenchmarkLongParam captures two param values of n bytes each, as a token or an encoded ID would be.
func BenchmarkLongParam(b *testing.B) {
	for _, n := range []int{32, 256} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			r := gorouter.New()
			r.GET("/files/{bucket}/{key}", noop)
			serveLoop(b, r, "GET", "/files"+repeat(strings.Repeat("v", n), 2))
		})
	}
}

// BenchmarkWide serves the first, the middle and the last registered of n literal siblings once per op.
// The siblings start with one of 26 letters, so several share a first byte.
func BenchmarkWide(b *testing.B) {
	for _, n := range []int{16, 256} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			r := gorouter.New()
			paths := make([]string, n)
			for i := range paths {
				paths[i] = "/" + string(rune('a'+i%26)) + "-resource-" + strconv.Itoa(i) + "/items"
				r.GET(paths[i], noop)
			}
			reqs := []*http.Request{
				httptest.NewRequest("GET", paths[0], nil),
				httptest.NewRequest("GET", paths[n/2], nil),
				httptest.NewRequest("GET", paths[n-1], nil),
			}

			w := &discardWriter{header: http.Header{}}
			req := new(http.Request)

			b.ReportAllocs()
			for b.Loop() {
				for _, template := range reqs {
					*req = *template
					r.ServeHTTP(w, req)
				}
			}
		})
	}
}

func BenchmarkMiddleware(b *testing.B) {
	r := gorouter.New()
	r.Use("/", passThrough, passThrough, passThrough)
	r.GET("/users/new", noop)
	serveLoop(b, r, "GET", "/users/new")
}

func BenchmarkNotFound(b *testing.B) {
	r := gorouter.New(gorouter.WithNotFound(http.HandlerFunc(noop)))
	r.GET("/users/{id}", noop)
	serveLoop(b, r, "GET", "/missing/path")
}

func BenchmarkMethodNotAllowed(b *testing.B) {
	r := gorouter.New(gorouter.WithMethodNotAllowed(http.HandlerFunc(noop)))
	r.GET("/users/{id}", noop)
	serveLoop(b, r, "POST", "/users/42")
}

func BenchmarkMount(b *testing.B) {
	sub := gorouter.New()
	sub.GET("/status", noop)
	r := gorouter.New()
	r.Mount("/v1", sub)
	serveLoop(b, r, "GET", "/v1/status")
}

// BenchmarkAPI routes every request of a realistic API once per op and reports the cost per request.
func BenchmarkAPI(b *testing.B) {
	r := gorouter.New()
	reqs := make([]*http.Request, 0, len(benchdata.API))
	for _, route := range benchdata.API {
		r.Handle(route.Method, route.Pattern, http.HandlerFunc(noop))
		reqs = append(reqs, httptest.NewRequest(route.Method, route.Path, nil))
	}

	w := &discardWriter{header: http.Header{}}
	req := new(http.Request)

	b.ReportAllocs()
	for b.Loop() {
		for _, template := range reqs {
			*req = *template
			r.ServeHTTP(w, req)
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(reqs)), "ns/req")
}
