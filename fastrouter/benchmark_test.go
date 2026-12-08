package fastrouter_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/valyala/fasthttp"

	"github.com/vardius/gorouter/v5/fastrouter"
	"github.com/vardius/gorouter/v5/internal/benchdata"
)

// serveLoop serves the request repeatedly on one reused ctx, resetting its user values as fasthttp's server does.
// The URI is parsed once, so the loop measures routing rather than fasthttp's parser.
func serveLoop(b *testing.B, r *fastrouter.Router, method, uri string) {
	ctx := new(fasthttp.RequestCtx)
	ctx.Request.Header.SetMethod(method)
	ctx.Request.SetRequestURI(uri)

	b.ReportAllocs()
	for b.Loop() {
		r.HandleFastHTTP(ctx)
		ctx.ResetUserValues()
	}
}

// repeat joins n copies of segment into a path.
func repeat(segment string, n int) string {
	return strings.Repeat("/"+segment, n)
}

func BenchmarkStatic(b *testing.B) {
	for _, n := range []int{1, 5, 20} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			r := fastrouter.New()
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
			r := fastrouter.New()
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
			r := fastrouter.New()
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
			r := fastrouter.New()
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
			r := fastrouter.New()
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
			r := fastrouter.New()
			paths := make([]string, n)
			for i := range paths {
				paths[i] = "/" + string(rune('a'+i%26)) + "-resource-" + strconv.Itoa(i) + "/items"
				r.GET(paths[i], noop)
			}
			ctxs := make([]*fasthttp.RequestCtx, 0, 3)
			for _, path := range []string{paths[0], paths[n/2], paths[n-1]} {
				ctx := new(fasthttp.RequestCtx)
				ctx.Request.Header.SetMethod("GET")
				ctx.Request.SetRequestURI(path)
				ctxs = append(ctxs, ctx)
			}

			b.ReportAllocs()
			for b.Loop() {
				for _, ctx := range ctxs {
					r.HandleFastHTTP(ctx)
					ctx.ResetUserValues()
				}
			}
		})
	}
}

func BenchmarkMiddleware(b *testing.B) {
	r := fastrouter.New()
	r.Use("/", passThrough, passThrough, passThrough)
	r.GET("/users/new", noop)
	serveLoop(b, r, "GET", "/users/new")
}

func BenchmarkNotFound(b *testing.B) {
	r := fastrouter.New(fastrouter.WithNotFound(noop))
	r.GET("/users/{id}", noop)
	serveLoop(b, r, "GET", "/missing/path")
}

func BenchmarkMethodNotAllowed(b *testing.B) {
	r := fastrouter.New(fastrouter.WithMethodNotAllowed(noop))
	r.GET("/users/{id}", noop)
	serveLoop(b, r, "POST", "/users/42")
}

// BenchmarkMount includes parsing the URI on every run, because the mount rewrites the path.
func BenchmarkMount(b *testing.B) {
	sub := fastrouter.New()
	sub.GET("/status", noop)
	r := fastrouter.New()
	r.Mount("/v1", sub.HandleFastHTTP)

	ctx := new(fasthttp.RequestCtx)
	ctx.Request.Header.SetMethod("GET")

	b.ReportAllocs()
	for b.Loop() {
		ctx.Request.SetRequestURI("/v1/status")
		r.HandleFastHTTP(ctx)
		ctx.ResetUserValues()
	}
}

// BenchmarkAPI routes every request of a realistic API once per op and reports the cost per request.
func BenchmarkAPI(b *testing.B) {
	r := fastrouter.New()
	ctxs := make([]*fasthttp.RequestCtx, 0, len(benchdata.API))
	for _, route := range benchdata.API {
		r.Handle(route.Method, route.Pattern, noop)

		ctx := new(fasthttp.RequestCtx)
		ctx.Request.Header.SetMethod(route.Method)
		ctx.Request.SetRequestURI(route.Path)
		ctxs = append(ctxs, ctx)
	}

	b.ReportAllocs()
	for b.Loop() {
		for _, ctx := range ctxs {
			r.HandleFastHTTP(ctx)
			ctx.ResetUserValues()
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(ctxs)), "ns/req")
}
