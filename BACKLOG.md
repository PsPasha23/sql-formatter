# Backlog

## Tokenizer

- **Negative numbers as one token.** A `-` directly followed by a digit becomes
  part of the Number (`-1`, `a = -1`), unless the token before it is a value
  (Ident, Number, String, RParen, NULL). `a-1` and `a -1` stay subtraction;
  `- 1` (with a space) stays Operator + Number. See the TODO in `tokenizer.go`.
  Update the `-1` test to expect `Number(-1)`.

- **Adjacent strings `'it' 's'`.** Today this gives two String tokens, which is
  correct SQL. The test expecting one token was removed. Decide: keep two
  tokens and add a test for that, or test `'it''s'` (already covered) instead.

## Formatter

- **`IN` is not a keyword.** `where x in (1, 2)` formats as `WHERE x in(1, 2)`:
  `in` stays lowercase and loses its space because it is treated like a
  function name. Fix: add `IN` (and probably `LIKE`, `BETWEEN`, `EXISTS`,
  `DISTINCT`) to the keyword list, then add a formatter test.
