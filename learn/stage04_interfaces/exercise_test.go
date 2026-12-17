package stage04_interfaces

import (
	"testing"
)

type robot struct{}

func (robot) Name() string { return "robot" }
func TestDeposit(t *testing.T) {
	a := Wallet{Account{Balance: 10}}
	if err := a.Deposit(5); err != nil || a.Balance != 15 {
		t.Fatal(a, err)
	}
	for _, n := range []int{0, -2} {
		if err := a.Deposit(n); err == nil || a.Balance != 15 {
			t.Fatal("invalid deposit changed state")
		}
	}
}
func TestGreet(t *testing.T) {
	if Greet(&User{Label: "Go"}) != "hello, Go" || Greet(robot{}) != "hello, robot" || Greet(nil) != "anonymous" {
		t.Fatal("interface dispatch")
	}
}
func TestOptionalName(t *testing.T) {
	if OptionalName(nil) != nil {
		t.Fatal("typed nil is not a nil interface")
	}
	u := &User{Label: "Ada"}
	if OptionalName(u) != u {
		t.Fatal("identity")
	}
}
