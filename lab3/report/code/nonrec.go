func isPrime(n int) bool { 		// 1
	if n < 2 {					// 2
		return false			// 3
	}
	for i := 2; i < n; i++ {	// 4
		if n == i {				// 5
			return true			// 6
		}
		if n%i == 0 {			// 7
			return false		// 8
		}
		if i*i > n {			// 9
			return true			// 10
		}
	}
	return true					// 11
}