func isPrime(n, div int) bool {	// 1
	if n == div {				// 2
		return true				// 3
	}
	if n%div == 0 {				// 4
		return false			// 5
	}
	if div*div > n {			// 6
		return true				// 7
	}
	return isPrime(n, div+1)	// 8
}