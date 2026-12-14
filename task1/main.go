package main

import "fmt"

// Factorize returns the prime factorization of n, e.g. "360 = 2^3 * 3^2 * 5".
func Factorize(n int) string {
	if n < 2 {
		return fmt.Sprintf("%d has no prime factors", n)
	}

	result := fmt.Sprintf("%d = ", n)
	separator := ""
	rest := n

	// A divisor p is tested only while p*p <= rest.
	for p := 2; p*p <= rest; p++ {
		if rest%p != 0 {
			continue
		}
		power := 0
		for rest%p == 0 {
			rest /= p
			power++
		}
		result += separator + formatFactor(p, power)
		separator = " * "
	}

	// Whatever is left above 1 is a prime factor itself.
	if rest > 1 {
		result += separator + formatFactor(rest, 1)
	}
	return result
}

func formatFactor(p, power int) string {
	if power == 1 {
		return fmt.Sprintf("%d", p)
	}
	return fmt.Sprintf("%d^%d", p, power)
}

// IsPerfect reports whether the sum of proper divisors of n equals n.
func IsPerfect(n int) bool {
	if n < 2 {
		return false
	}
	sum := 1
	for d := 2; d*d <= n; d++ {
		if n%d != 0 {
			continue
		}
		sum += d
		// Add the paired divisor, but do not count a square root twice.
		if d != n/d {
			sum += n / d
		}
	}
	return sum == n
}

// IsArmstrong reports whether the sum of digits^k equals n,
// where k is the number of digits.
func IsArmstrong(n int) bool {
	if n < 0 {
		return false
	}

	k := 0
	for m := n; m > 0; m /= 10 {
		k++
	}

	sum := 0
	for m := n; m > 0; m /= 10 {
		digit := m % 10
		term := 1
		for i := 0; i < k; i++ {
			term *= digit
		}
		sum += term
	}
	return sum == n
}

func main() {
	for _, n := range []int{360, 97, 1001, 1024, 1} {
		fmt.Println(Factorize(n))
	}

	const limit = 10000

	fmt.Printf("Perfect numbers up to %d:", limit)
	for n := 1; n <= limit; n++ {
		if IsPerfect(n) {
			fmt.Print(" ", n)
		}
	}
	fmt.Println()

	fmt.Printf("Armstrong numbers up to %d:", limit)
	for n := 1; n <= limit; n++ {
		if IsArmstrong(n) {
			fmt.Print(" ", n)
		}
	}
	fmt.Println()
}
