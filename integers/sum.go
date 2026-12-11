package integers

func Reduce[A, B any](collection []A, f func(B, A) B, initValue B) B {
	var result = initValue
	for _, x := range collection {
		result = f(result, x)
	}
	return result
}

type Transaction struct {
	From string
	To   string
	Sum  float64
}

func BalanceFor(transactions []Transaction, name string) float64 {
	adjustBalance := func(currentBalance float64, t Transaction) float64 {

		if t.From == name {
			return currentBalance - t.Sum
		}
		if t.To == name {
			return currentBalance + t.Sum
		}
		return currentBalance
	}
	return Reduce(transactions, adjustBalance, 0.0)
}

func Sum(numbers []int) int {
	add := func(acc, x int) int { return acc + x }
	return Reduce(numbers, add, 0)
}

func SumAll(slicesOfNumbers ...[]int) []int {
	var sums []int
	for _, numbers := range slicesOfNumbers {
		sums = append(sums, Sum(numbers))
	}

	return sums
}

func SumAllTails(slicesOfNumbers ...[]int) []int {
	sumTail := func(acc, x []int) []int {
		if len(x) == 0 {
			return append(acc, 0)
		} else {
			tail := x[1:]
			return append(acc, Sum(tail))
		}
	}
	return Reduce(slicesOfNumbers, sumTail, []int{})
}
