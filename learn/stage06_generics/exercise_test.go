package stage06_generics

import (
	"reflect"
	"strconv"
	"testing"
)

func TestIndex(t *testing.T) {
	if Index([]int{2, 1, 2}, 2) != 0 || Index([]string{"a", "b"}, "b") != 1 || Index[int](nil, 0) != -1 || Index([]int{1}, 9) != -1 {
		t.Fatal("index")
	}
}
func TestMap(t *testing.T) {
	xs := []int{2, 3}
	got := Map(xs, strconv.Itoa)
	if !reflect.DeepEqual(got, []string{"2", "3"}) || !reflect.DeepEqual(xs, []int{2, 3}) {
		t.Fatal(got, xs)
	}
	if len(Map([]int(nil), strconv.Itoa)) != 0 {
		t.Fatal("empty")
	}
}
func TestSet(t *testing.T) {
	got := Set([]string{"a", "b", "a"})
	if len(got) != 2 {
		t.Fatal(got)
	}
	if _, ok := got["a"]; !ok {
		t.Fatal("missing")
	}
	empty := Set[int](nil)
	empty[1] = struct{}{}
}
