package main

import (
	"fmt"
	"os"
	"strings"
)

type TokenType string

const (
	KEYWORD       TokenType = "KEYWORD"
	IDENTIFIER    TokenType = "IDENTIFIER"
	CONSTANT_INT  TokenType = "CONSTANT_INT"
	CONSTANT_BOOL TokenType = "CONSTANT_BOOL"
	CONSTANT_STR  TokenType = "CONSTANT_STR"
	OPERATOR      TokenType = "OPERATOR"
	DELIMITER     TokenType = "DELIMITER"
	UNKNOWN       TokenType = "UNKNOWN"
)

type Token struct {
	Type  TokenType
	Value string
}

// Ключевые слова C++ (встречающиеся в программе)
var keywords = map[string]bool{
	"using":     true,
	"namespace": true,
	"void":      true,
	"int":       true,
	"bool":      true,
	"while":     true,
	"for":       true,
	"if":        true,
	"else":      true,
	"return":    true,
	"cout":      true,
	"endl":      true,
	"std":       true,
}

// Булевы литералы
var booleans = map[string]bool{
	"true":  true,
	"false": true,
}

// Операторы (в порядке убывания длины, чтобы распознавать многознаковые)
var operators = []string{"<<", "++", "==", "&&", "%", "=", "+", "-", "<", ">"}

// Разделители
var delimiters = map[rune]bool{
	';': true, ',': true, '{': true, '}': true,
	'(': true, ')': true, '[': true, ']': true,
}

type Lexer struct {
	input  string
	pos    int
	line   int
	col    int
	tokens []Token
	errors []string
}

func NewLexer(input string) *Lexer {
	return &Lexer{
		input:  input,
		pos:    0,
		line:   1,
		col:    1,
		tokens: []Token{},
		errors: []string{},
	}
}

// Текущий символ или 0 при выходе за границы
func (l *Lexer) current() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	return rune(l.input[l.pos])
}

// Продвижение на один символ с учётом строк/столбцов
func (l *Lexer) advance() {
	if l.current() == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	l.pos++
}

// Пропуск пробельных символов
func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) {
		c := l.current()
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			l.advance()
		} else {
			break
		}
	}
}

// Пропуск препроцессорной директивы (начиная с #)
func (l *Lexer) skipPreprocessorDirective() {
	for l.pos < len(l.input) && l.current() != '\n' {
		l.advance()
	}
	if l.current() == '\n' {
		l.advance()
	}
}

func isIdentifierLetter(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isDigit(c rune) bool {
	return c >= '0' && c <= '9'
}

// Чтение идентификатора или ключевого слова
func (l *Lexer) readIdentifier() string {
	start := l.pos
	for isIdentifierLetter(l.current()) || isDigit(l.current()) {
		l.advance()
	}
	return l.input[start:l.pos]
}

// Чтение целочисленной константы с проверкой ошибок
func (l *Lexer) readInteger() (string, bool) {
	start := l.pos
	for isDigit(l.current()) {
		l.advance()
	}
	lexeme := l.input[start:l.pos]

	// Некорректное число: буквы сразу после цифр (например, "10abc")
	if l.pos < len(l.input) && isIdentifierLetter(l.current()) {
		for isIdentifierLetter(l.current()) || isDigit(l.current()) {
			l.advance()
		}
		badLexeme := l.input[start:l.pos]
		l.errors = append(l.errors, fmt.Sprintf("Некорректное число с буквами '%s' на строке %d, столбце %d",
			badLexeme, l.line, l.col))
		return badLexeme, false
	}

	// Вещественное число (не поддерживается) – точка с цифрой после неё
	if l.pos < len(l.input) && l.current() == '.' {
		next := l.peek()
		if isDigit(next) {
			l.errors = append(l.errors, fmt.Sprintf("Вещественные константы не поддерживаются (обнаружена точка в числе) на строке %d, столбце %d",
				l.line, l.col))
			// Проглатываем всё число с плавающей точкой
			for isDigit(l.current()) || l.current() == '.' || l.current() == 'e' || l.current() == 'E' || l.current() == '+' || l.current() == '-' {
				l.advance()
			}
			return l.input[start:l.pos], false
		}
	}
	return lexeme, true
}

// Чтение строковой константы (в двойных кавычках)
func (l *Lexer) readString() (string, bool) {
	start := l.pos
	l.advance() // пропустить открывающую кавычку

	for {
		if l.pos >= len(l.input) {
			l.errors = append(l.errors, fmt.Sprintf("Незакрытая строковая константа на строке %d", l.line))
			return l.input[start:l.pos], false
		}
		c := l.current()
		if c == '"' {
			l.advance()
			break
		}
		// Экранированные последовательности
		if c == '\\' {
			l.advance() // обратный слеш
			if l.pos < len(l.input) {
				l.advance() // экранированный символ
			}
			continue
		}
		l.advance()
	}
	return l.input[start:l.pos], true
}

// Вспомогательная: следующий символ без сдвига
func (l *Lexer) peek() rune {
	if l.pos+1 >= len(l.input) {
		return 0
	}
	return rune(l.input[l.pos+1])
}

// Попытка считать оператор из заданного списка
func (l *Lexer) tryReadOperator() (string, bool) {
	for _, op := range operators {
		if strings.HasPrefix(l.input[l.pos:], op) {
			return op, true
		}
	}
	return "", false
}

// Главный метод разбора
func (l *Lexer) Tokenize() {
	for l.pos < len(l.input) {
		l.skipWhitespace()
		if l.pos >= len(l.input) {
			break
		}

		c := l.current()

		// Директива препроцессора (#include и т.п.)
		if c == '#' {
			l.skipPreprocessorDirective()
			continue
		}

		// Идентификатор / ключевое слово / булева константа
		if isIdentifierLetter(c) {
			word := l.readIdentifier()
			if keywords[word] {
				l.tokens = append(l.tokens, Token{KEYWORD, word})
			} else if booleans[word] {
				l.tokens = append(l.tokens, Token{CONSTANT_BOOL, word})
			} else {
				l.tokens = append(l.tokens, Token{IDENTIFIER, word})
			}
			continue
		}

		// Целочисленная константа
		if isDigit(c) {
			num, ok := l.readInteger()
			if ok {
				l.tokens = append(l.tokens, Token{CONSTANT_INT, num})
			} else {
				l.tokens = append(l.tokens, Token{UNKNOWN, num})
			}
			continue
		}

		// Строковая константа
		if c == '"' {
			str, ok := l.readString()
			if ok {
				l.tokens = append(l.tokens, Token{CONSTANT_STR, str})
			} else {
				l.tokens = append(l.tokens, Token{UNKNOWN, str})
			}
			continue
		}

		// Оператор
		if op, found := l.tryReadOperator(); found {
			l.tokens = append(l.tokens, Token{OPERATOR, op})
			l.pos += len(op) // сдвигаем вручную, advance() не используем
			// обновим line/col для кол-ва символов оператора (упрощённо)
			l.col += len(op)
			continue
		}

		// Разделитель
		if delimiters[c] {
			l.tokens = append(l.tokens, Token{DELIMITER, string(c)})
			l.advance()
			continue
		}

		// Недопустимый символ
		l.errors = append(l.errors, fmt.Sprintf("Недопустимый символ '%c' (U+%04X) на строке %d, столбце %d",
			c, c, l.line, l.col))
		l.tokens = append(l.tokens, Token{UNKNOWN, string(c)})
		l.advance()
	}
}

func main() {
	// Чтение файла: аргумент командной строки или clean.cpp по умолчанию
	filePath := "clean.cpp"
	if len(os.Args) > 1 {
		filePath = os.Args[1]
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка чтения файла %s: %v\n", filePath, err)
		os.Exit(1)
	}
	source := string(data)

	fmt.Fprintf(os.Stderr, "Лексический анализ файла %s...\n", filePath)

	lexer := NewLexer(source)
	lexer.Tokenize()

	// Вывод таблицы токенов
	fmt.Println("Лексема     | Тип")
	fmt.Println("------------+----------------------")
	for _, tok := range lexer.tokens {
		fmt.Printf("%-12s| %s\n", tok.Value, tok.Type)
	}

	// Список пар для синтаксического анализатора
	var tokenPairs []string
	for _, tok := range lexer.tokens {
		tokenPairs = append(tokenPairs, fmt.Sprintf("(%s, %s)", tok.Type, tok.Value))
	}
	fmt.Println()
	fmt.Println("[" + strings.Join(tokenPairs, ", ") + "]")

	// Информационные сообщения и ошибки
	if len(lexer.errors) > 0 {
		fmt.Println("\nЛексические ошибки:")
		for _, errMsg := range lexer.errors {
			fmt.Println("  -", errMsg)
		}
		fmt.Printf("Анализ завершён с %d ошибками.\n", len(lexer.errors))
	} else {
		fmt.Printf("\nЛексический анализ завершён успешно. Найдено %d токенов. Ошибок нет.\n", len(lexer.tokens))
	}
}