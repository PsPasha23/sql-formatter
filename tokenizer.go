package main

import (
	"fmt"
	"strings"
)

type TokenType int

const (
	EOF TokenType = iota
	Keyword
	Ident
	Number
	String
	Operator
	Comma
	LParen
	RParen
	Dot
	Semicolon
)

var tokenTypeNames = [...]string{
	EOF:       "EOF",
	Keyword:   "Keyword",
	Ident:     "Ident",
	Number:    "Number",
	String:    "String",
	Operator:  "Operator",
	Comma:     "Comma",
	LParen:    "LParen",
	RParen:    "RParen",
	Dot:       "Dot",
	Semicolon: "Semicolon",
}

func (t TokenType) String() string { return tokenTypeNames[t] }

type Token struct {
	Type  TokenType
	Value string // original source text
	Pos   int    // byte offset in input
}

var keywords = map[string]bool{
	"SELECT": true, "FROM": true, "WHERE": true, "AND": true, "OR": true,
	"NOT": true, "AS": true, "ON": true,
	"GROUP": true, "BY": true, "ORDER": true, "HAVING": true, "LIMIT": true,
	"ASC": true, "DESC": true,
	"JOIN": true, "INNER": true, "LEFT": true, "RIGHT": true, "FULL": true,
	"OUTER": true, "CROSS": true,
	"IS": true, "NULL": true,
}

// Two-char operators are checked before single-char ones.
var twoCharOps = []string{"<>", "!=", "<=", ">=", "||"}

const oneCharOps = "=<>+-*/%"

func Tokenize(src string) ([]Token, error) {
	var toks []Token
	i := 0
	for i < len(src) {
		c := src[i]
		start := i

		switch {
		case isSpace(c):
			i++
			continue

		case isIdentStart(c):
			for i < len(src) && isIdentPart(src[i]) {
				i++
			}
			word := src[start:i]
			typ := Ident
			if keywords[strings.ToUpper(word)] {
				typ = Keyword
			}
			toks = append(toks, Token{typ, word, start})
			continue

		// TODO: treat "-" directly followed by a digit as part of the Number
		// (e.g. "-1", "a = -1") unless the previous token is a value
		// (Ident, Number, String, RParen, NULL); "a-1" must stay subtraction.
		case isDigit(c) || (c == '.' && i+1 < len(src) && isDigit(src[i+1])):
			for i < len(src) && isDigit(src[i]) {
				i++
			}
			if i < len(src) && src[i] == '.' {
				i++
				for i < len(src) && isDigit(src[i]) {
					i++
				}
			}
			toks = append(toks, Token{Number, src[start:i], start})
			continue

		case c == '\'':
			i++
			for {
				if i >= len(src) {
					return nil, fmt.Errorf("unterminated string at position %d", start)
				}
				if src[i] == '\'' {
					if i+1 < len(src) && src[i+1] == '\'' {
						i += 2 // escaped quote
						continue
					}
					i++
					break
				}
				i++
			}
			toks = append(toks, Token{String, src[start:i], start})
			continue
		}

		if i+1 < len(src) {
			pair := src[i : i+2]
			matched := false
			for _, op := range twoCharOps {
				if pair == op {
					matched = true
					break
				}
			}
			if matched {
				toks = append(toks, Token{Operator, pair, start})
				i += 2
				continue
			}
		}

		var typ TokenType
		switch {
		case c == ',':
			typ = Comma
		case c == '(':
			typ = LParen
		case c == ')':
			typ = RParen
		case c == '.':
			typ = Dot
		case c == ';':
			typ = Semicolon
		case strings.IndexByte(oneCharOps, c) >= 0:
			typ = Operator
		default:
			return nil, fmt.Errorf("unexpected character %q at position %d", c, start)
		}
		toks = append(toks, Token{typ, src[i : i+1], start})
		i++
	}
	toks = append(toks, Token{EOF, "", len(src)})
	return toks, nil
}

func isSpace(c byte) bool      { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }
func isDigit(c byte) bool      { return c >= '0' && c <= '9' }
func isIdentStart(c byte) bool { return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isIdentPart(c byte) bool  { return isIdentStart(c) || isDigit(c) }
