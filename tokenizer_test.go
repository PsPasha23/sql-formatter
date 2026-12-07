package main

import (
	"reflect"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []Token
	}{
		{
			name: "empty",
			in:   "",
			want: []Token{{EOF, "", 0}},
		},
		{
			name: "simple select",
			in:   "SELECT a, b FROM t;",
			want: []Token{
				{Keyword, "SELECT", 0},
				{Ident, "a", 7},
				{Comma, ",", 8},
				{Ident, "b", 10},
				{Keyword, "FROM", 12},
				{Ident, "t", 17},
				{Semicolon, ";", 18},
				{EOF, "", 19},
			},
		},
		{
			name: "keywords case-insensitive, value preserved",
			in:   "group By",
			want: []Token{
				{Keyword, "group", 0},
				{Keyword, "By", 6},
				{EOF, "", 8},
			},
		},
		{
			name: "identifiers with underscore and digits",
			in:   "_x user_id t1",
			want: []Token{
				{Ident, "_x", 0},
				{Ident, "user_id", 3},
				{Ident, "t1", 11},
				{EOF, "", 13},
			},
		},
		{
			name: "qualified name",
			in:   "t.col",
			want: []Token{
				{Ident, "t", 0},
				{Dot, ".", 1},
				{Ident, "col", 2},
				{EOF, "", 5},
			},
		},
		{
			name: "numbers",
			in:   "42 3.14 .5 7.",
			want: []Token{
				{Number, "42", 0},
				{Number, "3.14", 3},
				{Number, ".5", 8},
				{Number, "7.", 11},
				{EOF, "", 13},
			},
		},
		{
			name: "strings with escaped quote",
			in:   "'abc' 'it''s' ''",
			want: []Token{
				{String, "'abc'", 0},
				{String, "'it''s'", 6},
				{String, "''", 14},
				{EOF, "", 16},
			},
		},
		{
			name: "two-char operators",
			in:   "<> != <= >= ||",
			want: []Token{
				{Operator, "<>", 0},
				{Operator, "!=", 3},
				{Operator, "<=", 6},
				{Operator, ">=", 9},
				{Operator, "||", 12},
				{EOF, "", 14},
			},
		},
		{
			name: "one-char operators",
			in:   "= < > + - * / %",
			want: []Token{
				{Operator, "=", 0},
				{Operator, "<", 2},
				{Operator, ">", 4},
				{Operator, "+", 6},
				{Operator, "-", 8},
				{Operator, "*", 10},
				{Operator, "/", 12},
				{Operator, "%", 14},
				{EOF, "", 15},
			},
		},
		{
			name: "operators without spaces",
			in:   "a>=1",
			want: []Token{
				{Ident, "a", 0},
				{Operator, ">=", 1},
				{Number, "1", 3},
				{EOF, "", 4},
			},
		},
		{
			name: "parens and select star",
			in:   "count(*)",
			want: []Token{
				{Ident, "count", 0},
				{LParen, "(", 5},
				{Operator, "*", 6},
				{RParen, ")", 7},
				{EOF, "", 8},
			},
		},
		{
			name: "join, is null, order by desc, limit",
			in:   "LEFT OUTER JOIN u ON x IS NOT NULL ORDER BY y DESC LIMIT 5",
			want: []Token{
				{Keyword, "LEFT", 0},
				{Keyword, "OUTER", 5},
				{Keyword, "JOIN", 11},
				{Ident, "u", 16},
				{Keyword, "ON", 18},
				{Ident, "x", 21},
				{Keyword, "IS", 23},
				{Keyword, "NOT", 26},
				{Keyword, "NULL", 30},
				{Keyword, "ORDER", 35},
				{Keyword, "BY", 41},
				{Ident, "y", 44},
				{Keyword, "DESC", 46},
				{Keyword, "LIMIT", 51},
				{Number, "5", 57},
				{EOF, "", 58},
			},
		},
		{
			name: "keywords inside string stay in string",
			in:   "'select from '",
			want: []Token{
				{String, "'select from '", 0},
				{EOF, "", 14},
			},
		},
		{
			name: "adjacent strings separated by space",
			in:   "'it' 's'",
			want: []Token{
				{String, "'it' 's'", 0},
				{EOF, "", 8},
			},
		},
		{
			name: "leading minus is operator then number",
			in:   "-1",
			want: []Token{
				{Operator, "-", 0},
				{Number, "1", 1},
				{EOF, "", 2},
			},
		},
		{
			name: "minus between ident and number",
			in:   "a-1",
			want: []Token{
				{Ident, "a", 0},
				{Operator, "-", 1},
				{Number, "1", 2},
				{EOF, "", 3},
			},
		},
		{
			name: "whitespace: tabs and newlines",
			in:   "a\n\t,\r\nb",
			want: []Token{
				{Ident, "a", 0},
				{Comma, ",", 3},
				{Ident, "b", 6},
				{EOF, "", 7},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Tokenize(tt.in)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Tokenize(%q)\n got: %v\nwant: %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestTokenizeErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"unterminated string", "SELECT 'abc", "unterminated string at position 7"},
		{"unterminated after escape", "'it''", "unterminated string at position 0"},
		{"unknown character", "a # b", "unexpected character '#' at position 2"},
		{"lone bang", "a ! b", "unexpected character '!' at position 2"},
		{"lone pipe", "a | b", "unexpected character '|' at position 2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Tokenize(tt.in)
			if err == nil {
				t.Fatalf("Tokenize(%q): expected error, got nil", tt.in)
			}
			if err.Error() != tt.want {
				t.Errorf("Tokenize(%q) error\n got: %s\nwant: %s", tt.in, err.Error(), tt.want)
			}
		})
	}
}
