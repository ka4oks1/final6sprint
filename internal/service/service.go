package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Converter(str string) string {

	if len(str) == 0 {
		errors.New("Пустая строка")
		return ""
	}

	if strings.TrimFunc(str, func(r rune) bool {
		return r == '.' || r == '-' || r == '/' || r == ' '

	}) == "" {
		str = morse.ToText(str)
		return str

	}
	str = morse.ToMorse(str)
	return str
}
