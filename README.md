# sqlfmt

A small SQL formatter CLI written in Go, using only the standard library.
It reads SQL from stdin and writes formatted SQL to stdout.

```sql
-- input
select a, count(*) from users u left join orders o on u.id = o.uid where a = 1 and b = 'x' or c is null order by a desc limit 10;

-- output
SELECT a, count(*)
FROM users u
LEFT JOIN orders o ON u.id = o.uid
WHERE a = 1
  AND b = 'x'
  OR c IS NULL
ORDER BY a DESC
LIMIT 10;
```

## Commands

| What | Command |
|---|---|
| Build | `go build -o sqlfmt .` |
| Format a file | `./sqlfmt < query.sql` |
| Format a string | `echo "select a from t" \| ./sqlfmt` |
| Format and save | `./sqlfmt < query.sql > formatted.sql` |
| Run without building | `echo "select a from t" \| go run .` |
| Run all tests | `go test ./...` |
| Run tests with names | `go test -v ./...` |
| Run tokenizer tests only | `go test -run TestTokenize -v ./...` |
| Run formatter tests only | `go test -run TestFormat -v ./...` |
| Format and vet the code | `gofmt -l . && go vet ./...` |

Errors (for example an unterminated string) go to stderr, and the exit code is 1:

```
$ echo "select 'oops" | ./sqlfmt
sqlfmt: unterminated string at position 7
```

## How it works

Two steps: `Tokenize` turns the input into tokens, then `Format` builds the
output from those tokens. No regex.

| File | Purpose |
|---|---|
| `tokenizer.go` | `Tokenize(src) ([]Token, error)` |
| `formatter.go` | `Format(toks) string` |
| `main.go` | stdin → tokenize → format → stdout |
| `tokenizer_test.go`, `formatter_test.go` | Table-driven tests |
| `BACKLOG.md` | Deferred work |

### Tokens

| Type | Examples |
|---|---|
| `Keyword` | `SELECT`, `from` (matched ignoring case) |
| `Ident` | `users`, `user_id`, `t1` |
| `Number` | `42`, `3.14`, `.5` |
| `String` | `'abc'`, `'it''s'` (`''` is an escaped quote) |
| `Operator` | `=` `<>` `!=` `<` `<=` `>` `>=` `+` `-` `*` `/` `%` `\|\|` |
| `Comma`, `LParen`, `RParen`, `Dot`, `Semicolon` | `,` `(` `)` `.` `;` |
| `EOF` | end of input |

Whitespace is skipped. Any other character is an error.

### Keywords

`SELECT FROM WHERE AND OR NOT AS ON`
`GROUP BY ORDER HAVING LIMIT ASC DESC`
`JOIN INNER LEFT RIGHT FULL OUTER CROSS`
`IS NULL`

Any other word is an identifier.

### Formatting rules

1. Keywords are uppercased. Identifiers, strings and numbers stay as written.
2. `SELECT`, `FROM`, `WHERE`, `GROUP BY`, `ORDER BY`, `HAVING`, `LIMIT` start a new line.
3. Joins start a new line at their first word (`LEFT OUTER JOIN` breaks before `LEFT` only).
4. `AND` and `OR` start a new line, indented 2 spaces.
5. No space before `,` `)` `;`, none after `(`, none around `.`, and none between a function name and `(`. One space everywhere else.
6. Output ends with a single newline. Empty input gives empty output.

## Known limitations

- `-1` is two tokens (`-` and `1`).
- `IN`, `LIKE`, `BETWEEN`, `EXISTS`, `DISTINCT` are not keywords yet, so `x in (1, 2)` formats as `x in(1, 2)`.
- Subqueries get line breaks but no extra indentation.
- `LEFT(...)` used as a function is treated as a join and gets a line break.
- No comments (`--`, `/* */`), double-quoted identifiers or placeholders (`?`, `$1`).

See [BACKLOG.md](BACKLOG.md) for the planned fixes.
