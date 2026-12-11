package generics

import (
	"testing"

	"example.com/hello/integers"
)

func TestAssertFunctions(t *testing.T) {
	t.Run("asserting on integers", func(t *testing.T) {
		AssertEqual(t, 1, 1)
		AssertNotEqual(t, 1, 2)
	})

	t.Run("asserting on strings", func(t *testing.T) {
		AssertEqual(t, "hello", "hello")
		AssertNotEqual(t, "hello", "Grace")
	})
}

func TestReduce(t *testing.T) {
	t.Run("multiplication of all elements", func(t *testing.T) {
		multiply := func(x, y int) int {
			return x * y
		}
		AssertEqual(t, integers.Reduce([]int{1, 2, 3}, multiply, 1), 6)
	})

	t.Run("concatenete strings", func(t *testing.T) {
		concatenete := func(x, y string) string {
			return x + y
		}
		AssertEqual(t, integers.Reduce([]string{"a", "b", "c"}, concatenete, ""), "abc")
	})
}

func TestBadBank(t *testing.T) {
	transactions := []integers.Transaction{
		{
			From: "Chris",
			To:   "Riya",
			Sum:  100,
		},
		{
			From: "Adil",
			To:   "Chris",
			Sum:  25,
		},
	}
	AssertEqual(t, integers.BalanceFor(transactions, "Riya"), 100)
	AssertEqual(t, integers.BalanceFor(transactions, "Chris"), -75)
	AssertEqual(t, integers.BalanceFor(transactions, "Adil"), -25)
}

func AssertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %+v want %+v", got, want)
	}
}

func AssertNotEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got == want {
		t.Errorf("didn't want %+v", got)
	}
}

func AssertTrue(t *testing.T, got bool) {
	t.Helper()
	if !got {
		t.Errorf("got %v, want true", got)
	}
}

func AssertFalse(t *testing.T, got bool) {
	t.Helper()
	if got {
		t.Errorf("got %v, want false", got)
	}
}
