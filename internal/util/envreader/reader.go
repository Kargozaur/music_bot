package envreader

import (
	"os"
	"strings"
)

func Read(key, fallback string) string {
	str, ok := os.LookupEnv(key)
	if ok && trim(str) != "" {
		return str
	}

	return fallback
}

func trim(str string) string {
	return strings.TrimSpace(str)
}
