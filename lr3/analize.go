package main

import (
	"fmt"
	"os"
	"strings"
)

// =====================================================================
// ЧАСТЬ 1. ЛЕКСИЧЕСКИЙ АНАЛИЗАТОР (ИЗ ЛР2)
// =====================================================================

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

var keywords = map[string]bool{
	"using": true, "namespace": true, "void": true, "int": true,
	"bool": true, "while": true, "for": true, "if": true,
	"else": true, "return": true, "cout": true, "endl": true, "std": true,
}

var booleans = map[string]bool{
	"true": true, "false": true,
}

var operators = []string{"<<", "++", "==", "&&", "%", "=", "+", "-", "<", ">"}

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
	return &Lexer{input: input, pos: 0, line: 1, col: 1}
}

func (l *Lexer) current() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	return rune(l.input[l.pos])
}

func (l *Lexer) advance() {
	if l.current() == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	l.pos++
}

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

func (l *Lexer) readIdentifier() string {
	start := l.pos
	for isIdentifierLetter(l.current()) || isDigit(l.current()) {
		l.advance()
	}
	return l.input[start:l.pos]
}

func (l *Lexer) readInteger() (string, bool) {
	start := l.pos
	for isDigit(l.current()) {
		l.advance()
	}
	return l.input[start:l.pos], true
}

func (l *Lexer) readString() (string, bool) {
	start := l.pos
	l.advance() // пропуск кавычки "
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
		l.advance()
	}
	return l.input[start:l.pos], true
}

func (l *Lexer) tryReadOperator() (string, bool) {
	for _, op := range operators {
		if strings.HasPrefix(l.input[l.pos:], op) {
			return op, true
		}
	}
	return "", false
}

func (l *Lexer) Tokenize() {
	for l.pos < len(l.input) {
		l.skipWhitespace()
		if l.pos >= len(l.input) {
			break
		}

		c := l.current()

		if c == '#' {
			l.skipPreprocessorDirective()
			continue
		}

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

		if isDigit(c) {
			num, ok := l.readInteger()
			if ok {
				l.tokens = append(l.tokens, Token{CONSTANT_INT, num})
			} else {
				l.tokens = append(l.tokens, Token{UNKNOWN, num})
			}
			continue
		}

		if c == '"' {
			str, ok := l.readString()
			if ok {
				l.tokens = append(l.tokens, Token{CONSTANT_STR, str})
			} else {
				l.tokens = append(l.tokens, Token{UNKNOWN, str})
			}
			continue
		}

		if op, found := l.tryReadOperator(); found {
			l.tokens = append(l.tokens, Token{OPERATOR, op})
			l.pos += len(op)
			l.col += len(op)
			continue
		}

		if delimiters[c] {
			l.tokens = append(l.tokens, Token{DELIMITER, string(c)})
			l.advance()
			continue
		}

		l.errors = append(l.errors, fmt.Sprintf("Недопустимый символ '%c' на строке %d", c, l.line))
		l.tokens = append(l.tokens, Token{UNKNOWN, string(c)})
		l.advance()
	}
}

// =====================================================================
// ЧАСТЬ 2. УЗЛЫ AST
// =====================================================================

type ASTNode interface {
	Print(indent string, isLast bool)
}

func printField(indent string, name string, value string, isLast bool) {
	marker := "├── "
	if isLast {
		marker = "└── "
	}
	fmt.Printf("%s%s%s: %s\n", indent, marker, name, value)
}

func printNode(indent string, name string, isLast bool) string {
	marker := "├── "
	if isLast {
		marker = "└── "
	}
	fmt.Printf("%s%s%s\n", indent, marker, name)
	if isLast {
		return indent + "    "
	}
	return indent + "│   "
}

type ProgramNode struct {
	Declarations []ASTNode
}

func (n *ProgramNode) Print(indent string, isLast bool) {
	fmt.Println("Program")
	for i, decl := range n.Declarations {
		if decl != nil {
			decl.Print(indent, i == len(n.Declarations)-1)
		}
	}
}

type UsingNamespaceNode struct {
	Namespace string
}

func (n *UsingNamespaceNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, "UsingNamespace", isLast)
	printField(nextIndent, "name", n.Namespace, true)
}

type ParamNode struct {
	Type    string
	Name    string
	IsArray bool
}

type FunctionDeclNode struct {
	ReturnType string
	Name       string
	Params     []ParamNode
	Body       ASTNode
}

func (n *FunctionDeclNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, fmt.Sprintf("FunctionDecl (%s)", n.Name), isLast)
	printField(nextIndent, "return_type", n.ReturnType, false)

	// Вывод параметров функции
	paramStr := []string{}
	for _, p := range n.Params {
		arrMarker := ""
		if p.IsArray {
			arrMarker = "[]"
		}
		paramStr = append(paramStr, fmt.Sprintf("%s %s%s", p.Type, p.Name, arrMarker))
	}
	printField(nextIndent, "parameters", "("+strings.Join(paramStr, ", ")+")", false)

	if n.Body != nil {
		n.Body.Print(nextIndent, true)
	} else {
		printField(nextIndent, "body", "nil", true)
	}
}

type VarDeclNode struct {
	Type      string
	Name      string
	IsArray   bool
	ArraySize string
	InitValue ASTNode
}

func (n *VarDeclNode) Print(indent string, isLast bool) {
	arrSize := ""
	if n.IsArray {
		arrSize = "[" + n.ArraySize + "]"
	}
	nextIndent := printNode(indent, fmt.Sprintf("VarDecl (%s%s %s)", n.Type, arrSize, n.Name), isLast)
	if n.InitValue != nil {
		n.InitValue.Print(nextIndent, true)
	}
}

type ArrayInitNode struct {
	Elements []ASTNode
}

func (n *ArrayInitNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, "ArrayInitializer", isLast)
	for i, el := range n.Elements {
		if el != nil {
			el.Print(nextIndent, i == len(n.Elements)-1)
		}
	}
}

type AssignNode struct {
	Left  ASTNode
	Right ASTNode
}

func (n *AssignNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, "AssignStmt", isLast)
	leftIndent := printNode(nextIndent, "left", false)
	if n.Left != nil {
		n.Left.Print(leftIndent, true)
	} else {
		printField(leftIndent, "error", "nil", true)
	}
	rightIndent := printNode(nextIndent, "right", true)
	if n.Right != nil {
		n.Right.Print(rightIndent, true)
	} else {
		printField(rightIndent, "error", "nil", true)
	}
}

type ArrayIndexNode struct {
	ArrayName string
	Index     ASTNode
}

func (n *ArrayIndexNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, fmt.Sprintf("ArrayIndex (%s)", n.ArrayName), isLast)
	if n.Index != nil {
		n.Index.Print(nextIndent, true)
	} else {
		printField(nextIndent, "index", "nil", true)
	}
}

type IfNode struct {
	Condition  ASTNode
	ThenBranch ASTNode
	ElseBranch ASTNode
}

func (n *IfNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, "IfStmt", isLast)
	condIndent := printNode(nextIndent, "condition", false)
	if n.Condition != nil {
		n.Condition.Print(condIndent, true)
	} else {
		printField(condIndent, "error", "nil", true)
	}

	if n.ElseBranch != nil {
		thenIndent := printNode(nextIndent, "then", false)
		if n.ThenBranch != nil {
			n.ThenBranch.Print(thenIndent, true)
		} else {
			printField(thenIndent, "error", "nil", true)
		}
		elseIndent := printNode(nextIndent, "else", true)
		n.ElseBranch.Print(elseIndent, true)
	} else {
		thenIndent := printNode(nextIndent, "then", true)
		if n.ThenBranch != nil {
			n.ThenBranch.Print(thenIndent, true)
		} else {
			printField(thenIndent, "error", "nil", true)
		}
	}
}

type WhileNode struct {
	Condition ASTNode
	Body      ASTNode
}

func (n *WhileNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, "WhileStmt", isLast)
	condIndent := printNode(indent, "condition", false)
	if n.Condition != nil {
		n.Condition.Print(condIndent, true)
	} else {
		printField(condIndent, "error", "nil", true)
	}
	bodyIndent := printNode(nextIndent, "body", true)
	if n.Body != nil {
		n.Body.Print(bodyIndent, true)
	} else {
		printField(bodyIndent, "error", "nil", true)
	}
}

type ForNode struct {
	Init      ASTNode
	Condition ASTNode
	Post      ASTNode
	Body      ASTNode
}

func (n *ForNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, "ForStmt", isLast)
	initInd := printNode(nextIndent, "init", false)
	if n.Init != nil {
		n.Init.Print(initInd, true)
	} else {
		printField(initInd, "error", "nil", true)
	}
	condInd := printNode(nextIndent, "condition", false)
	if n.Condition != nil {
		n.Condition.Print(condInd, true)
	} else {
		printField(condInd, "error", "nil", true)
	}
	postInd := printNode(nextIndent, "post", false)
	if n.Post != nil {
		n.Post.Print(postInd, true)
	} else {
		printField(postInd, "error", "nil", true)
	}
	bodyInd := printNode(nextIndent, "body", true)
	if n.Body != nil {
		n.Body.Print(bodyInd, true)
	} else {
		printField(bodyInd, "error", "nil", true)
	}
}

type BlockNode struct {
	Statements []ASTNode
}

func (n *BlockNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, "Block", isLast)
	for i, stmt := range n.Statements {
		if stmt != nil {
			stmt.Print(nextIndent, i == len(n.Statements)-1)
		}
	}
}

type CoutNode struct {
	Expressions []ASTNode
}

func (n *CoutNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, "CoutStmt", isLast)
	for i, expr := range n.Expressions {
		if expr != nil {
			expr.Print(nextIndent, i == len(n.Expressions)-1)
		}
	}
}

type ReturnNode struct {
	Value ASTNode
}

func (n *ReturnNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, "ReturnStmt", isLast)
	if n.Value != nil {
		n.Value.Print(nextIndent, true)
	} else {
		printField(nextIndent, "value", "nil", true)
	}
}

type BinaryOpNode struct {
	Left     ASTNode
	Operator string
	Right    ASTNode
}

func (n *BinaryOpNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, fmt.Sprintf("BinaryOp (%s)", n.Operator), isLast)
	if n.Left != nil {
		n.Left.Print(nextIndent, false)
	} else {
		printField(nextIndent, "left", "nil", false)
	}
	if n.Right != nil {
		n.Right.Print(nextIndent, true)
	} else {
		printField(nextIndent, "right", "nil", true)
	}
}

type IdentifierNode struct {
	Name string
}

func (n *IdentifierNode) Print(indent string, isLast bool) {
	printField(indent, "Identifier", n.Name, isLast)
}

type LiteralNode struct {
	Value string
	Type  string
}

func (n *LiteralNode) Print(indent string, isLast bool) {
	printField(indent, "Literal", fmt.Sprintf("%s (%s)", n.Value, n.Type), isLast)
}

type FuncCallNode struct {
	Name string
	Args []ASTNode
}

func (n *FuncCallNode) Print(indent string, isLast bool) {
	nextIndent := printNode(indent, fmt.Sprintf("FuncCall (%s)", n.Name), isLast)
	for i, arg := range n.Args {
		if arg != nil {
			arg.Print(nextIndent, i == len(n.Args)-1)
		}
	}
}

// =====================================================================
// ЧАСТЬ 3. ПАРСЕР
// =====================================================================

type Parser struct {
	tokens []Token
	pos    int
	errors []string
}

func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens, pos: 0}
}

func (p *Parser) current() Token {
	if p.pos >= len(p.tokens) {
		return Token{Type: "EOF", Value: ""}
	}
	return p.tokens[p.pos]
}

func (p *Parser) advance() Token {
	t := p.current()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return t
}

func (p *Parser) error(msg string) {
	p.errors = append(p.errors, msg)
}

func (p *Parser) consumeValue(val string, expectedMsg string) Token {
	curr := p.current()
	if curr.Value == val {
		return p.advance()
	}
	p.error(fmt.Sprintf("Ошибка: ожидалось '%s' (%s), получено '%s'", val, expectedMsg, curr.Value))
	return p.advance()
}

func (p *Parser) consumeType(tType TokenType, expectedMsg string) Token {
	curr := p.current()
	if curr.Type == tType {
		return p.advance()
	}
	p.error(fmt.Sprintf("Ошибка: ожидался тип %s (%s), получено '%s'", tType, expectedMsg, curr.Value))
	return p.advance()
}

func (p *Parser) Parse() ASTNode {
	program := &ProgramNode{Declarations: []ASTNode{}}
	for p.pos < len(p.tokens) && p.current().Type != "EOF" {
		curr := p.current()
		if curr.Value == "using" {
			program.Declarations = append(program.Declarations, p.parseUsingNamespace())
		} else if curr.Value == "int" || curr.Value == "void" || curr.Value == "bool" {
			program.Declarations = append(program.Declarations, p.parseGlobalDeclOrFunc())
		} else {
			p.error(fmt.Sprintf("Ошибка верхнего уровня: неверный токен '%s'", curr.Value))
			p.advance()
		}
	}
	return program
}

func (p *Parser) parseUsingNamespace() ASTNode {
	p.consumeValue("using", "using")
	p.consumeValue("namespace", "namespace")
	// ИСПРАВЛЕНО: используем consumeValue вместо consumeType для "std"
	ns := p.consumeValue("std", "std") 
	p.consumeValue(";", "semicolon")
	return &UsingNamespaceNode{Namespace: ns.Value}
}

func (p *Parser) parseGlobalDeclOrFunc() ASTNode {
	retType := p.advance().Value
	nameTok := p.consumeType(IDENTIFIER, "имя функции/переменной")

	// Если скобка - парсим как функцию
	if p.current().Value == "(" {
		p.advance() // (
		var params []ParamNode
		for p.current().Value != ")" && p.current().Type != "EOF" {
			pType := p.advance().Value // int, bool...
			pName := p.consumeType(IDENTIFIER, "имя параметра").Value
			isArray := false
			if p.current().Value == "[" {
				p.advance()
				p.consumeValue("]", "]")
				isArray = true
			}
			params = append(params, ParamNode{Type: pType, Name: pName, IsArray: isArray})
			if p.current().Value == "," {
				p.advance()
			}
		}
		p.consumeValue(")", ")")
		body := p.parseBlock()
		return &FunctionDeclNode{
			ReturnType: retType,
			Name:       nameTok.Value,
			Params:     params,
			Body:       body,
		}
	}

	// Иначе это переменная или массив глобально
	return p.parseVarDeclTail(retType, nameTok.Value)
}

func (p *Parser) parseVarDeclTail(tType, name string) ASTNode {
	isArray := false
	arraySize := ""
	if p.current().Value == "[" {
		p.advance() // [
		isArray = true
		if p.current().Type == CONSTANT_INT {
			arraySize = p.advance().Value
		}
		p.consumeValue("]", "]")
	}

	var init ASTNode = nil
	if p.current().Value == "=" {
		p.advance() // =
		if p.current().Value == "{" {
			p.advance() // {
			var elements []ASTNode
			for p.current().Value != "}" && p.current().Type != "EOF" {
				elements = append(elements, p.parseExpression())
				if p.current().Value == "," {
					p.advance()
				}
			}
			p.consumeValue("}", "}")
			init = &ArrayInitNode{Elements: elements}
		} else {
			init = p.parseExpression()
		}
	}
	p.consumeValue(";", ";")
	return &VarDeclNode{Type: tType, Name: name, IsArray: isArray, ArraySize: arraySize, InitValue: init}
}

func (p *Parser) parseBlock() ASTNode {
	p.consumeValue("{", "{")
	block := &BlockNode{Statements: []ASTNode{}}
	for p.pos < len(p.tokens) && p.current().Value != "}" && p.current().Type != "EOF" {
		stmt := p.parseStatement()
		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
	}
	p.consumeValue("}", "}")
	return block
}

func (p *Parser) parseStatement() ASTNode {
	curr := p.current()
	switch curr.Value {
	case "int", "bool":
		tType := p.advance().Value
		name := p.consumeType(IDENTIFIER, "имя переменной").Value
		return p.parseVarDeclTail(tType, name)

	case "if":
		p.advance() // if
		p.consumeValue("(", "(")
		cond := p.parseExpression()
		p.consumeValue(")", ")")
		thenB := p.parseBlockOrStatement()
		var elseB ASTNode = nil
		if p.current().Value == "else" {
			p.advance()
			elseB = p.parseBlockOrStatement()
		}
		return &IfNode{Condition: cond, ThenBranch: thenB, ElseBranch: elseB}

	case "while":
		p.advance() // while
		p.consumeValue("(", "(")
		cond := p.parseExpression()
		p.consumeValue(")", ")")
		body := p.parseBlockOrStatement()
		return &WhileNode{Condition: cond, Body: body}

	case "for":
		p.advance() // for
		p.consumeValue("(", "(")

		// Инициализация цикла (например, int j = 0)
		var init ASTNode
		if p.current().Value == "int" || p.current().Value == "bool" {
			tType := p.advance().Value
			name := p.consumeType(IDENTIFIER, "имя счетчика").Value
			p.consumeValue("=", "=")
			val := p.parseExpression()
			init = &VarDeclNode{Type: tType, Name: name, InitValue: val}
		} else {
			init = p.parseExpression()
		}
		p.consumeValue(";", ";")

		cond := p.parseExpression()
		p.consumeValue(";", ";")

		// Инкремент (например, j++ или i = i + 1)
		var post ASTNode
		if p.current().Type == IDENTIFIER {
			name := p.advance().Value
			if p.current().Value == "++" {
				p.advance()
				post = &AssignNode{
					Left: &IdentifierNode{Name: name},
					Right: &BinaryOpNode{
						Left:     &IdentifierNode{Name: name},
						Operator: "+",
						Right:    &LiteralNode{Value: "1", Type: "CONSTANT_INT"},
					},
				}
			} else if p.current().Value == "=" {
				p.advance() // =
				post = &AssignNode{Left: &IdentifierNode{Name: name}, Right: p.parseExpression()}
			}
		}
		p.consumeValue(")", ")")

		body := p.parseBlockOrStatement()
		return &ForNode{Init: init, Condition: cond, Post: post, Body: body}

	case "cout":
		p.advance() // cout
		var exprs []ASTNode
		for p.current().Value == "<<" {
			p.advance() // <<
			if p.current().Value == "endl" {
				p.advance()
				exprs = append(exprs, &IdentifierNode{Name: "endl"})
			} else {
				exprs = append(exprs, p.parseExpression())
			}
		}
		p.consumeValue(";", ";")
		return &CoutNode{Expressions: exprs}

	case "return":
		p.advance() // return
		expr := p.parseExpression()
		p.consumeValue(";", ";")
		return &ReturnNode{Value: expr}

	case "{":
		return p.parseBlock()

	default:
		// Выражения присваивания, вызова функций или инкремента (например, arr[j] = temp, bubbleSort(...) или i++)
		expr := p.parseExpression()
		if p.current().Value == "=" {
			p.advance() // =
			right := p.parseExpression()
			p.consumeValue(";", ";")
			return &AssignNode{Left: expr, Right: right}
		}
		if p.current().Value == "++" {
			p.advance() // ++
			p.consumeValue(";", ";")
			// Представим как присваивание
			if id, ok := expr.(*IdentifierNode); ok {
				return &AssignNode{
					Left: id,
					Right: &BinaryOpNode{
						Left:     id,
						Operator: "+",
						Right:    &LiteralNode{Value: "1", Type: "CONSTANT_INT"},
					},
				}
			}
		}
		if p.current().Value == ";" {
			p.advance()
		}
		return expr
	}
}

func (p *Parser) parseBlockOrStatement() ASTNode {
	if p.current().Value == "{" {
		return p.parseBlock()
	}
	return p.parseStatement()
}

func (p *Parser) parseExpression() ASTNode {
	return p.parseComparison()
}

func (p *Parser) parseComparison() ASTNode {
	left := p.parseAdditive()
	for p.current().Value == "<" || p.current().Value == ">" || p.current().Value == "==" || p.current().Value == "&&" {
		op := p.advance().Value
		right := p.parseAdditive()
		left = &BinaryOpNode{Left: left, Operator: op, Right: right}
	}
	return left
}

func (p *Parser) parseAdditive() ASTNode {
	left := p.parsePrimary()
	for p.current().Value == "+" || p.current().Value == "-" || p.current().Value == "%" {
		op := p.advance().Value
		right := p.parsePrimary()
		left = &BinaryOpNode{Left: left, Operator: op, Right: right}
	}
	return left
}

func (p *Parser) parsePrimary() ASTNode {
	curr := p.current()
	if curr.Type == CONSTANT_INT {
		p.advance()
		return &LiteralNode{Value: curr.Value, Type: "CONSTANT_INT"}
	}
	if curr.Type == CONSTANT_BOOL {
		p.advance()
		return &LiteralNode{Value: curr.Value, Type: "CONSTANT_BOOL"}
	}
	if curr.Type == CONSTANT_STR {
		p.advance()
		return &LiteralNode{Value: curr.Value, Type: "CONSTANT_STR"}
	}
	if curr.Type == IDENTIFIER {
		name := p.advance().Value

		// Обработка обращения по индексу массива arr[j]
		if p.current().Value == "[" {
			p.advance() // [
			idx := p.parseExpression()
			p.consumeValue("]", "]")
			return &ArrayIndexNode{ArrayName: name, Index: idx}
		}

		// Вызов функции bubbleSort(numbers, size)
		if p.current().Value == "(" {
			p.advance() // (
			var args []ASTNode
			for p.current().Value != ")" && p.current().Type != "EOF" {
				args = append(args, p.parseExpression())
				if p.current().Value == "," {
					p.advance()
				}
			}
			p.consumeValue(")", ")")
			return &FuncCallNode{Name: name, Args: args}
		}

		return &IdentifierNode{Name: name}
	}
	if curr.Value == "(" {
		p.advance()
		expr := p.parseExpression()
		p.consumeValue(")", ")")
		return expr
	}
	p.error(fmt.Sprintf("Ошибка выражения: непредвиденный токен '%s'", curr.Value))
	return &IdentifierNode{Name: "error"}
}

// =====================================================================
// ТОЧКА ВХОДА И ЗАПУСК
// =====================================================================

func main() {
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

	// Шаг 1: Токенизация
	lexer := NewLexer(source)
	lexer.Tokenize()

	if len(lexer.errors) > 0 {
		fmt.Println("Лексические ошибки:")
		for _, e := range lexer.errors {
			fmt.Println(" -", e)
		}
		os.Exit(1)
	}

	// Шаг 2: Синтаксический анализ
	parser := NewParser(lexer.tokens)
	ast := parser.Parse()

	// Шаг 3: Вывод AST в консоль
	fmt.Println("Абстрактное синтаксическое дерево (AST):")
	if ast != nil {
		ast.Print("", true)
	}

	if len(parser.errors) > 0 {
		fmt.Println("\nСинтаксические ошибки:")
		for _, e := range parser.errors {
			fmt.Println(" -", e)
		}
		fmt.Printf("\nАнализ завершен с ошибками (%d шт.)\n", len(parser.errors))
	} else {
		fmt.Println("\nСинтаксический разбор выполнен успешно. Ошибок не найдено.")
	}
}