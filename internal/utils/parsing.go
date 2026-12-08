package utils

import (
	"fmt"
	"strings"
)

func ParseInput(input string) (string, error) {
	i := strings.Split(strings.TrimSpace(input), " ")

	if len(i) != 1 {
		return "", fmt.Errorf("just one command required")
	}

	return i[0], nil
}
