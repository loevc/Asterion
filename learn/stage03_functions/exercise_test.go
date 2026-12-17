package stage03_functions

import (
	"testing"
)

func TestSum(t *testing.T) {
	if Sum() != 0 || Sum(1, -2, 3) != 2 {
		t.Fatal("sum")
	}
	xs := []int{4, 5}
	if Sum(xs...) != 9 {
		t.Fatal("slice expansion")
	}
}
func TestNewCounter(t *testing.T) {
	a, b := NewCounter(0), NewCounter(10)
	if a() != 1 || a() != 2 || b() != 11 || a() != 3 {
		t.Fatal("closure state")
	}
}
func TestIncrement(t *testing.T) {
	n := 4
	Increment(&n)
	if n != 5 {
		t.Fatal(n)
	}
	Increment(nil)
}
