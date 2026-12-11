package integers

func Reduce[A any](collection []A, f func(A, A) A, initValue A) A {
	var result = initValue
	for _, x := range collection {
		result = f(result, x)
	}
	return result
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
	var sums []int
	for _, numbers := range slicesOfNumbers {
		if len(numbers) == 0 {
			sums = append(sums, 0)
		} else {

			tail := numbers[1:]
			sums = append(sums, Sum(tail))
		}
	}

	return sums
}
