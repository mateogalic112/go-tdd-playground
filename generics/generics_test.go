package generics

import (
	"strings"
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
	var (
		riya  = integers.Account{Name: "Riya", Balance: 100}
		chris = integers.Account{Name: "Chris", Balance: 75}
		adil  = integers.Account{Name: "Adil", Balance: 200}

		transactions = []integers.Transaction{
			integers.NewTransaction(chris, riya, 100),
			integers.NewTransaction(adil, chris, 25),
		}
	)

	newBalanceFor := func(account integers.Account) float64 {
		return integers.NewBalanceFor(account, transactions).Balance
	}

	AssertEqual(t, newBalanceFor(riya), 200)
	AssertEqual(t, newBalanceFor(chris), 0)
	AssertEqual(t, newBalanceFor(adil), 175)
}

func TestFind(t *testing.T) {
	t.Run("find first even number", func(t *testing.T) {
		numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

		firstEvenNumber, found := integers.Find(numbers, func(x int) bool {
			return x%2 == 0
		})
		AssertTrue(t, found)
		AssertEqual(t, firstEvenNumber, 2)
	})

	type Person struct {
		Name string
	}

	t.Run("Find the best programmer", func(t *testing.T) {
		people := []Person{
			{Name: "Kent Beck"},
			{Name: "Martin Fowler"},
			{Name: "Mateo Galić"},
		}

		king, found := integers.Find(people, func(p Person) bool {
			return strings.Contains(p.Name, "Mateo")
		})

		AssertTrue(t, found)
		AssertEqual(t, king, Person{Name: "Mateo Galić"})
	})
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
