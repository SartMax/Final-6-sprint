package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// AutoDetectAndConvert автоматически определяет тип содержимого и конвертирует его
func AutoDetectAndConvert(input string) (string, error) {
	if isMorseCode(input) {
		// Конвертируем код Морзе в текст
		return morse.ToText(input), nil
	}
	// Конвертируем текст в код Морзе
	return morse.ToMorse(input), nil
}

// isMorseCode проверяет, является ли строка кодом Морзе
func isMorseCode(input string) bool {
	// Убираем лишние пробелы по краям
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return false
	}

	// Разбиваем на строки для анализа
	lines := strings.Split(trimmed, "\n")

	morseLines := 0
	totalLines := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		totalLines++

		// Разбиваем на слова (слова в коде Морзе разделяются тремя пробелами)
		words := strings.Split(line, "   ")

		validMorseWords := 0
		totalWords := 0

		for _, word := range words {
			word = strings.TrimSpace(word)
			if word == "" {
				continue
			}
			totalWords++

			// Разбиваем слово на символы (символы разделяются одним пробелом)
			chars := strings.Split(word, " ")

			validMorseChars := 0
			totalChars := 0

			for _, char := range chars {
				char = strings.TrimSpace(char)
				if char == "" {
					continue
				}
				totalChars++

				// Проверяем, состоит ли символ только из точек и тире
				isValidMorseChar := true
				for _, r := range char {
					if r != '.' && r != '-' {
						isValidMorseChar = false
						break
					}
				}

				if isValidMorseChar {
					validMorseChars++
				}
			}

			// Если более 80% символов в слове - валидные символы Морзе, считаем слово кодом Морзе
			if totalChars > 0 && float64(validMorseChars)/float64(totalChars) > 0.8 {
				validMorseWords++
			}
		}

		// Если более 80% слов в строке - код Морзе, считаем строку кодом Морзе
		if totalWords > 0 && float64(validMorseWords)/float64(totalWords) > 0.8 {
			morseLines++
		}
	}

	// Если более 80% строк являются кодом Морзе, считаем весь текст кодом Морзе
	if totalLines > 0 && float64(morseLines)/float64(totalLines) > 0.8 {
		return true
	}

	return false
}
