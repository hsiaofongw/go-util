package util

import "os"

func ReadFromConfigOrValue(value string, valueFile string) string {
	if value != "" {
		return value
	}
	if valueFile != "" {
		content, err := os.ReadFile(valueFile)
		if err != nil {
			return ""
		}
		return string(content)
	}
	return ""
}

func ReadValueOrDefault(value string, defaultValue string) string {
	if value != "" {
		return value
	}
	return defaultValue
}
