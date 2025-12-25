func CheckNumNonrec(n int) bool {
	if n < 0 {
		n = -n
	}
	if n <= 2 {
		return true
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

	return false
}