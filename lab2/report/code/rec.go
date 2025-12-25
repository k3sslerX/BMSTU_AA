func CheckNumRec(n int) bool {
	var isPrime func(n, div int) bool
	isPrime = func(n, div int) bool {
		if n == div {
			return true
		}
		if n%div == 0 {
			return false
		}
		if div*div > n {
			return true
		}

		return isPrime(n, div+1)
	}

	if n < 0 {
		n = -n
	}
	if n <= 2 {
		return true
	}

	return isPrime(n, 2)
}
