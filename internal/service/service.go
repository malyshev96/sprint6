package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

const alphabet = "абвгдеёжзийклмнопрстуфхцчшщъыьэюя"

func MorseOrText(r string) string {
	switch strings.ContainsAny(strings.ToLower(r), alphabet) {
	case true:
		return morse.ToMorse(r)
	case false:
		return morse.ToText(r)
	default:
		return ""
	}
}
