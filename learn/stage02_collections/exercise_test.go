package stage02_collections

import (
	"reflect"
	"testing"
)

func TestUnique(t *testing.T) {
	xs := []int{3, 1, 3, 2, 1}
	got := Unique(xs)
	if !reflect.DeepEqual(got, []int{3, 1, 2}) {
		t.Fatal(got)
	}
	if !reflect.DeepEqual(xs, []int{3, 1, 3, 2, 1}) {
		t.Fatal("input changed")
	}
	if len(Unique(nil)) != 0 {
		t.Fatal("empty")
	}
}
func TestClone(t *testing.T) {
	xs := []int{1, 2}
	got := Clone(xs)
	if !reflect.DeepEqual(got, xs) {
		t.Fatal(got)
	}
	got[0] = 9
	if xs[0] != 1 {
		t.Fatal("shared storage")
	}
	if Clone(nil) != nil {
		t.Fatal("nil expected")
	}
	if len(Clone([]int{})) != 0 {
		t.Fatal("empty")
	}
}
func TestFrequency(t *testing.T) {
	got := Frequency([]string{"go", "Go", "go"})
	if !reflect.DeepEqual(got, map[string]int{"go": 2, "Go": 1}) {
		t.Fatal(got)
	}
	empty := Frequency(nil)
	empty["ok"] = 1
	if empty["missing"] != 0 {
		t.Fatal("zero value")
	}
}
