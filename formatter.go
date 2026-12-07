package main

import "strings"

// Keywords that start a new line at column 0.
var clauseKeywords = map[string]bool{
	"SELECT": true, "FROM": true, "WHERE": true, "GROUP": true,
	"ORDER": true, "HAVING": true, "LIMIT": true,
}

// Words that can start a join phrase, e.g. LEFT OUTER JOIN.
var joinStarters = map[string]bool{
	"LEFT": true, "RIGHT": true, "FULL": true, "INNER": true, "CROSS": true,
}

// Format renders a token stream (as returned by Tokenize) as formatted SQL.
func Format(toks []Token) string {
	var b strings.Builder
	var prev Token
	first := true

	for _, t := range toks {
		if t.Type == EOF {
			break
		}
		text := t.Value
		if t.Type == Keyword {
			text = strings.ToUpper(text)
		}

		if !first {
			b.WriteString(separator(prev, t))
		}
		b.WriteString(text)
		prev = t
		first = false
	}

	if first {
		return ""
	}
	b.WriteString("\n")
	return b.String()
}

// separator returns what goes between prev and t: a newline (with indent),
// a single space, or nothing.
func separator(prev, t Token) string {
	if t.Type == Keyword {
		kw := strings.ToUpper(t.Value)
		prevKw := ""
		if prev.Type == Keyword {
			prevKw = strings.ToUpper(prev.Value)
		}
		switch {
		case clauseKeywords[kw], joinStarters[kw]:
			return "\n"
		case kw == "JOIN" && !joinStarters[prevKw] && prevKw != "OUTER":
			return "\n"
		case kw == "AND", kw == "OR":
			return "\n  "
		}
	}

	switch {
	case t.Type == Comma, t.Type == RParen, t.Type == Semicolon, t.Type == Dot:
		return ""
	case prev.Type == LParen, prev.Type == Dot:
		return ""
	case t.Type == LParen && prev.Type == Ident:
		return ""
	}
	return " "
}
