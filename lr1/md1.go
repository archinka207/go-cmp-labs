package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

func main() {
	var input string
	var filePath string

	// Чтение имени файла из аргументов командной строки
	if len(os.Args) > 1 {
		filePath = os.Args[1]
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка чтения файла: %v\n", err)
			os.Exit(1)
		}
		input = string(data)
	} else {
		fmt.Fprintf(os.Stderr, "Ошибка: не указано имя файла\n")
		os.Exit(1)
	}

	fmt.Fprintln(os.Stderr, "Запуск препроцессора...")

	// 1. Проверка на недопустимые управляющие символы
	if err := checkInvalidChars(input); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
		os.Exit(1)
	}

	// 2. Проверка на незакрытые многострочные комментарии
	if err := checkUnclosedComments(input); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
		os.Exit(1)
	}

	// 3. Удаление комментариев
	cleaned := removeComments(input)

	// 4. Очистка пробельных символов и пустых строк
	result := cleanWhitespace(cleaned)

	// 5. Перезапись исходного файла очищенным кодом
	err := os.WriteFile(filePath, []byte(result), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка записи файла: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "Файл %s успешно обработан и перезаписан.\n", filePath)
}

// Проверка на недопустимые символы (управляющие, кроме \t, \n, \r)
func checkInvalidChars(s string) error {
	for _, r := range s {
		if r < 32 && r != '\t' && r != '\n' && r != '\r' {
			return fmt.Errorf("обнаружен недопустимый символ с кодом %d (U+%04X)", r, r)
		}
	}
	return nil
}

// Проверка сбалансированности многострочных комментариев
func checkUnclosedComments(s string) error {
	open := strings.Count(s, "/*")
	close := strings.Count(s, "*/")
	if open > close {
		return fmt.Errorf("незакрытый многострочный комментарий (найдено %d '/*' и %d '*/')", open, close)
	}
	if close > open {
		return fmt.Errorf("лишний символ закрытия комментария '*/' (найдено %d '/*' и %d '*/')", open, close)
	}

	balance := 0
	for i := 0; i < len(s); i++ {
		if i+1 < len(s) && s[i] == '/' && s[i+1] == '*' {
			balance++
			i++
		} else if i+1 < len(s) && s[i] == '*' && s[i+1] == '/' {
			if balance == 0 {
				return fmt.Errorf("закрывающая последовательность '*/' без открывающей '/*'")
			}
			balance--
			i++
		}
	}
	if balance != 0 {
		return fmt.Errorf("незакрытый многострочный комментарий (баланс %d)", balance)
	}
	return nil
}

// Удаление комментариев
func removeComments(s string) string {
	multiLineRegex := regexp.MustCompile(`(?s)/\*.*?\*/`)
	singleLineRegex := regexp.MustCompile(`(?m)//.*$`)

	noMulti := multiLineRegex.ReplaceAllString(s, "")
	noComments := singleLineRegex.ReplaceAllString(noMulti, "")
	return noComments
}

// Удаление лишних пробелов, табуляций и пустых строк
func cleanWhitespace(s string) string {
	lines := strings.Split(s, "\n")
	var resultLines []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		spaceRegex := regexp.MustCompile(`[ \t]+`)
		cleaned := spaceRegex.ReplaceAllString(trimmed, " ")
		resultLines = append(resultLines, cleaned)
	}

	return strings.Join(resultLines, "\n")
}
