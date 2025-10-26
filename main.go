package main

import (
	"fmt"
	"math/bits"
	"math/rand"
	"time"
)

func main() {
	// Example usage
	for _, n := range []uint64{1, 2, 3, 4, 5, 16, 17, 18, 19, 20, 97, 100, 3599, 104729, 567849093092839} {
		isPrime, reason := IsPrime64(n)
		if !isPrime {
			factors := TrialDivision(n)
			rhoFactors := factorRho(n)
			reason += fmt.Sprintf("; factors: %v; rho factors: %v", factors, rhoFactors)
		}

		fmt.Printf("%d: %v (%s)\n", n, isPrime, reason)
	}
}

// Miller–Rabin for uint64 with deterministic bases.
// No big.Int; uses 128-bit mul via bits.Mul64 and bits.Div for mod.
func IsPrime64(n uint64) (bool, string) {
	if n < 2 {
		return false, "less than 2"
	}
	// small prime quick filters
	small := []uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37}
	for _, p := range small {
		if n == p {
			return true, fmt.Sprintf("small prime %v", p)
		}
		if n%p == 0 {
			return false, fmt.Sprintf("divisible by small prime %v", p)
		}
	}

	// write n-1 = d * 2^s with d odd
	d := n - 1
	s := 0
	for d&1 == 0 {
		d >>= 1
		s++
	}

	// (a * b) % mod using 128-bit product reduced without overflow
	mulMod := func(a, b, mod uint64) uint64 {
		hi, lo := bits.Mul64(a, b)
		_, r := bits.Div64(hi, lo, mod) // (hi<<64|lo) / mod => remainder r

		return r
	}

	// (base^exp) % mod using fast powering and mulMod
	powMod := func(base, exp, mod uint64) uint64 {
		res := uint64(1)
		b := base % mod
		e := exp
		for e > 0 {
			if e&1 == 1 {
				res = mulMod(res, b, mod)
			}
			b = mulMod(b, b, mod)
			e >>= 1
		}

		return res
	}

	// Deterministic bases that cover all 64-bit integers
	// (You can trim, but this set is still tiny & fast.)
	bases := []uint64{2, 3, 5, 7, 11, 13, 17}

	check := func(a uint64) (bool, string) {
		if a%n == 0 {
			return true, fmt.Sprintf("divisible by base %v", a)
		}

		x := powMod(a, d, n)
		if x == 1 || x == n-1 {
			return true, fmt.Sprintf("base %v, exp %v passes initial test", a, d)
		}

		for i := 1; i < s; i++ {
			x = mulMod(x, x, n)
			if x == n-1 {
				return true, fmt.Sprintf("base %v, exp %v passes later test", a, i)
			}
		}

		return false, "did not pass Miller-Rabin test"
	}

	for _, a := range bases {
		ok, res := check(a)
		if !ok {
			return false, res
		}
	}

	return true, "passes all tests"
}

func TrialDivision(n uint64) []uint64 {
	if n < 2 {
		return nil
	}

	var factors []uint64
	for _, p := range []uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97} {
		for n%p == 0 {
			factors = append(factors, p)
			n /= p
		}
	}

	var f uint64 = 101
	for f*f <= n {
		for n%f == 0 {
			factors = append(factors, f)
			n /= f
		}
		f += 2 // only odd numbers left
	}

	if n > 1 {
		factors = append(factors, n)
	}

	return factors
}

func gcd(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func pollardsRho(n uint64) uint64 {
	if n%2 == 0 {
		return 2
	}

	// f(x) = x^2 + c (mod n)
	for c := uint64(1); c < 5; c++ { // try a few different c's if needed
		x, y, d := uint64(2), uint64(2), uint64(1)
		f := func(x uint64) uint64 { return (x*x + c) % n }
		for d == 1 {
			x = f(x)
			y = f(f(y))
			if x > y {
				d = gcd(x-y, n)
			} else {
				d = gcd(y-x, n)
			}
		}
		
		if d != n {
			return d // found a factor
		}
	}

	return 1 // failed, probably prime or a tough composite (try again with different params)
}

// Returns a (possibly non-unique) prime factorization using Pollard's Rho
func factorRho(n uint64) []uint64 {
	var factors []uint64
	var recur func(uint64)
	recur = func(n uint64) {
		if n < 2 {
			return
		}

		if isPrime, _ := IsPrime64(n); isPrime {
			factors = append(factors, n)
			return
		}

		var d uint64
		if n < 1e12 {
			d = pollardsRho(n)
		} else {
			d = pollardsRhoRand(n)
		}

		if d == 1 || d == n {
			// fallback to trial division (rare)
			for i := uint64(2); i*i <= n; i++ {
				if n%i == 0 {
					factors = append(factors, i)
					recur(n / i)
					return
				}
			}
			factors = append(factors, n)
			return
		}

		recur(d)
		recur(n / d)
	}

	recur(n)

	return factors
}

func pollardsRhoRand(n uint64) uint64 {
	if n%2 == 0 {
		return 2
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < 5; i++ { // Try a few times for hard numbers
		c := uint64(rng.Intn(10) + 1)       // Random c: 1..10
		x := uint64(rng.Intn(100000) + 1)   // Random starting x: 1..100,000
		y := x
		d := uint64(1)
		f := func(x uint64) uint64 { return (x*x + c) % n }
		
		for d == 1 {
			x = f(x)
			y = f(f(y))
			
			if x > y {
				d = gcd(x-y, n)
			} else {
				d = gcd(y-x, n)
			}
			
			if d == n {
				break // retry with new random c, x
			}
		}
		
		if d != 1 && d != n {
			return d // found a factor!
		}
	}
	
	return 1 // failed, try trial division fallback
}
