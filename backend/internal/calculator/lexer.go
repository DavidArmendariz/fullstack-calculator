package calculator

import (
	"fmt"
	"math/big"
	"strings"
)

type tokenKind int

const (
	tokenEOF tokenKind = iota
	tokenNumber
	tokenPlus
	tokenMinus
	tokenStar
	tokenSlash
	tokenPercent
	tokenCaret
	tokenLParen
	tokenRParen
	tokenSqrt
)

type token struct {
	kind  tokenKind
	pos   int
	text  string
	value *big.Rat
}

func (t token) describe() string {
	switch t.kind {
	case tokenEOF:
		return "end of expression"
	case tokenNumber:
		return fmt.Sprintf("number %s", t.text)
	case tokenSqrt:
		return "sqrt"
	default:
		return fmt.Sprintf("'%s'", t.text)
	}
}

var singleCharTokens = map[rune]tokenKind{
	'+': tokenPlus,
	'-': tokenMinus,
	'*': tokenStar,
	'/': tokenSlash,
	'%': tokenPercent,
	'^': tokenCaret,
	'(': tokenLParen,
	')': tokenRParen,
}

type lexer struct {
	input     []rune
	pos       int
	maxDigits int
}

func newLexer(input []rune, maxDigits int) *lexer {
	return &lexer{input: input, maxDigits: maxDigits}
}

func (l *lexer) next() (token, error) {
	l.skipWhitespace()
	if l.pos >= len(l.input) {
		return token{kind: tokenEOF, pos: l.pos}, nil
	}
	start := l.pos
	r := l.input[l.pos]
	if kind, ok := singleCharTokens[r]; ok {
		l.pos++
		return token{kind: kind, pos: start, text: string(r)}, nil
	}
	switch {
	case isDigit(r) || r == '.':
		return l.number()
	case isLetter(r):
		return l.identifier()
	default:
		return token{}, newError(KindSyntax, start, "unexpected character %q", r)
	}
}

func (l *lexer) skipWhitespace() {
	for l.pos < len(l.input) {
		switch l.input[l.pos] {
		case ' ', '\t', '\n', '\r':
			l.pos++
		default:
			return
		}
	}
}

func (l *lexer) number() (token, error) {
	start := l.pos
	intDigits := l.consumeDigits()
	fracDigits := ""
	if l.pos < len(l.input) && l.input[l.pos] == '.' {
		l.pos++
		fracDigits = l.consumeDigits()
		if fracDigits == "" {
			return token{}, newError(KindSyntax, l.pos, "expected a digit after the decimal point")
		}
	}
	if l.pos < len(l.input) && l.input[l.pos] == '.' {
		return token{}, newError(KindSyntax, l.pos, "unexpected second decimal point")
	}
	if digits := len(intDigits) + len(fracDigits); digits > l.maxDigits {
		return token{}, newError(KindLimit, start, "number has %d digits, the maximum is %d", digits, l.maxDigits)
	}
	text := string(l.input[start:l.pos])
	return token{kind: tokenNumber, pos: start, text: text, value: decimalToRat(intDigits, fracDigits)}, nil
}

func (l *lexer) consumeDigits() string {
	start := l.pos
	for l.pos < len(l.input) && isDigit(l.input[l.pos]) {
		l.pos++
	}
	return string(l.input[start:l.pos])
}

func (l *lexer) identifier() (token, error) {
	start := l.pos
	for l.pos < len(l.input) && isLetter(l.input[l.pos]) {
		l.pos++
	}
	name := string(l.input[start:l.pos])
	if strings.ToLower(name) != "sqrt" {
		return token{}, newError(KindSyntax, start, "unknown name %q", name)
	}
	return token{kind: tokenSqrt, pos: start, text: name}, nil
}

func decimalToRat(intDigits, fracDigits string) *big.Rat {
	num, _ := new(big.Int).SetString("0"+intDigits+fracDigits, 10)
	den := pow10(len(fracDigits))
	return new(big.Rat).SetFrac(num, den)
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
