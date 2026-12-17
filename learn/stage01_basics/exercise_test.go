package stage01_basics

import (
	"testing"
)

func TestClassify(t *testing.T) {
	for _, tc := range []struct {
		n    int
		want string
	}{{-3, "negative"}, {0, "zero"}, {2, "positive"}} {
		t.Run(tc.want, func(t *testing.T) {
			if got := Classify(tc.n); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
func TestSumTo(t *testing.T) {
	for _, tc := range []struct{ n, want int }{{-1, 0}, {0, 0}, {1, 1}, {5, 15}} {
		if got := SumTo(tc.n); got != tc.want {
			t.Fatalf("SumTo(%d)=%d want %d", tc.n, got, tc.want)
		}
	}
}
func TestTextSize(t *testing.T) {
	for _, tc := range []struct {
		s    string
		b, r int
	}{{"", 0, 0}, {"Go你好", 8, 4}, {"🙂", 4, 1}} {
		b, r := TextSize(tc.s)
		if b != tc.b || r != tc.r {
			t.Fatalf("%q: got %d,%d want %d,%d", tc.s, b, r, tc.b, tc.r)
		}
	}
}
