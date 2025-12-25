package primenum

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

	if n < 2 {
		return false
	}

	return isPrime(n, 2)
}

func CheckNumNonRec(n int) bool {
	if n < 2 {
		return false
	}

	for i := 2; i < n; i++ {
		if n == i {
			return true
		}
		if n%i == 0 {
			return false
		}
		if i*i > n {
			return true
		}
	}

	return true
}
