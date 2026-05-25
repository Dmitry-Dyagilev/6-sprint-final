package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(text string) (string, error) {
	// Убираем пробелы по краям
	trimmed := strings.TrimSpace(text)

	// Проверяем пустоту
	if len(trimmed) == 0 {
		return "", errors.New("пустая строка или содержит только пробелы")
	}

	// Определяем тип данных
	hasMorseSymbols := strings.ContainsAny(trimmed, ".-")
	hasRussianLetters := strings.ContainsAny(
		trimmed,
		"абвгдеёжзийклмнопрстуфхцчшщъыьэюяАБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ",
	)

	switch {
	case hasMorseSymbols && !hasRussianLetters:
		// Это код Морзе — конвертируем в текст
		result := morse.ToText(trimmed)
		if result == "" {
			return "", errors.New("не удалось конвертировать код Морзе в текст")
		}
		return result, nil

	case !hasMorseSymbols && hasRussianLetters:
		// Это обычный текст — конвертируем в Морзе
		result := morse.ToMorse(trimmed)
		if result == "" {
			return "", errors.New("не удалось конвертировать текст в код Морзе")
		}
		return result, nil

	default:
		// Неоднозначность или неподдерживаемые символы
		return "", errors.New("строка содержит неоднозначные или неподдерживаемые символы")
	}
}
