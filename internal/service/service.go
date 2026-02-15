package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func InputConverter(input string) (string, error) {

	input = strings.TrimSpace(input)

	if input == "" {
		return "", errors.New("Пустая строка")
	}

	if strings.ContainsAny(input, ".-") {
		result := morse.ToText(input)

		return result, nil
	}

	result := morse.ToMorse(input)

	return result, nil
}
