package util

import (
	"strconv"
)

// GetNum attempts to parse a string to a number.
// If parsing is successful, it returns a pointer to the number.
// If parsing fails, it returns nil.
func GetNum(s string) *int {
	if num, err := strconv.Atoi(s); err == nil {
		return &num
	}
	return nil
}
