package stage05_errors

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestParseAge(t *testing.T) {
	for _, s := range []string{"0", "42", "150"} {
		n, err := ParseAge(s)
		if err != nil || n < 0 || n > 150 {
			t.Fatal(n, err)
		}
	}
	for _, s := range []string{"abc", "-1", "151", ""} {
		n, err := ParseAge(s)
		if n != 0 || !errors.Is(err, ErrInvalidAge) || !strings.Contains(err.Error(), s) {
			t.Fatalf("%q: %d %v", s, n, err)
		}
	}
}

type trackedReader struct {
	io.Reader
	closes   int
	closeErr error
}

func (r *trackedReader) Close() error { r.closes++; return r.closeErr }

type brokenReader struct{ err error }

func (r brokenReader) Read(p []byte) (int, error) { copy(p, "x"); return 1, r.err }
func TestReadAndClose(t *testing.T) {
	readErr, closeErr := errors.New("read"), errors.New("close")
	for _, tc := range []struct {
		name              string
		reader            io.Reader
		closeErr, wantErr error
		want              string
	}{{"ok", strings.NewReader("go"), nil, nil, "go"}, {"close", strings.NewReader("go"), closeErr, closeErr, "go"}, {"read", brokenReader{readErr}, nil, readErr, "x"}, {"both", brokenReader{readErr}, closeErr, readErr, "x"}} {
		t.Run(tc.name, func(t *testing.T) {
			r := &trackedReader{Reader: tc.reader, closeErr: tc.closeErr}
			got, err := ReadAndClose(r)
			if string(got) != tc.want || !errors.Is(err, tc.wantErr) || r.closes != 1 {
				t.Fatalf("data=%q err=%v closes=%d", got, err, r.closes)
			}
		})
	}
}
func TestDeferOrder(t *testing.T) {
	if got := DeferOrder(); !reflect.DeepEqual(got, []int{0, 2, 1}) {
		t.Fatal(got)
	}
}
