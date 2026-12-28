package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// startOf and endOf must agree with Span on every node.
func TestStartOfAndEndOf(t *testing.T) {
	sources := map[string]string{
		"chain.bzl": "x = 1 + 2 * 3 - a.b(c)[d][e:f] if g else not h\n" +
			"y, z = lambda p: p, {k: v for k in q if k}\n" +
			"def f[T](a: int, *b) -> str:\n    if a:\n        return\n    elif b:\n        return a, b\n    else:\n        for i in a:\n            pass\n" +
			"type A = list[int]\n",
	}
	// The golden files of the printer, where the test runs beside them.
	files, err := filepath.Glob("testdata/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		sources[name] = string(src)
	}
	for name, src := range sources {
		f, err := ParseDefault(name, []byte(src))
		if err != nil {
			continue // some golden files hold a syntax error
		}
		Walk(f, func(x Expr, _ []Expr) {
			if _, ok := x.(*File); ok {
				return
			}
			start, end := x.Span()
			if got := startOf(x); got != start {
				t.Errorf("%s: startOf(%T) = %v, want %v", name, x, got, start)
			}
			if got := endOf(x); got != end {
				t.Errorf("%s: endOf(%T) = %v, want %v", name, x, got, end)
			}
		})
	}
}

// Run with -benchtime=1x: each size is eight times the one before.
func BenchmarkParseLongChains(b *testing.B) {
	for _, shape := range []struct {
		name string
		src  func(int) string
	}{
		{"binary", func(n int) string { return "x = 1" + strings.Repeat(" + 1", n) + "\n" }},
		{"binary-comments", func(n int) string { return "# c\nx = 1" + strings.Repeat(" + 1", n) + " # c\ny = 1\n# c\n" }},
		// A comment above the chain keeps the parser looking for ends.
		{"method-comments", func(n int) string { return "w = 1  # w\nx = a" + strings.Repeat(".f(1)", n) + "\n" }},
		{"index-comments", func(n int) string { return "w = 1  # w\nx = a" + strings.Repeat("[0]", n) + "\n" }},
		{"elif", func(n int) string {
			return "def f(a):\n    if a:\n        pass\n" + strings.Repeat("    elif a:\n        pass\n", n)
		}},
	} {
		for _, size := range []struct {
			name string
			n    int
		}{{"2k", 2000}, {"16k", 16000}} {
			src := []byte(shape.src(size.n))
			b.Run(shape.name+"/"+size.name, func(b *testing.B) {
				for b.Loop() {
					if _, err := ParseBzl("a.bzl", src); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
