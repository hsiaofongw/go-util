package util

// Rounds x up to the nearest multiple of 2^n
func RoundUpToNthPowerOf2(x, n int32) int32 {
	var m int32 = 1 << n
	var mask int32 = m - 1
	var remainder int32 = x & mask
	if remainder != 0 {
		x ^= remainder
		x += m
	}

	return x
}
