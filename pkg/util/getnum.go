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

func GetNumWithDefaultInt(num *int, defaultVal int) int {
	if num == nil {
		return defaultVal
	}
	return *num
}

func GetNumWithDefaultInt64(num *int64, defaultVal int64) int64 {
	if num == nil {
		return defaultVal
	}
	return *num
}

func GetArrayWithDefaultString(arr []string, defaultVal []string) []string {
	if arr == nil || len(arr) == 0 {
		return defaultVal
	}
	return arr
}
