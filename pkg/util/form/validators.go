package form

import (
	"fmt"
	"strconv"
)

func CheckASN(asn string) (bool, error) {
	if asn == "" {
		return false, fmt.Errorf("asn must not be empty")
	}

	const upLimit int64 = (1 << 32) - 1
	upLimitStr := fmt.Sprintf("%d", upLimit)
	if len(asn) > len(upLimitStr) {
		return false, fmt.Errorf("asn too long")
	}

	val, err := strconv.ParseInt(asn, 10, 64)
	if err != nil {

		return false, fmt.Errorf("not a number")
	}

	if val < 0 || val > upLimit {
		return false, fmt.Errorf("asn should within 1 to 2^32 - 1 inclusively")
	}

	return true, nil
}
