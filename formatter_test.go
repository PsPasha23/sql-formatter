package main

import "testing"

func TestFormat(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "empty input",
			in:   "",
			want: "",
		},
		{
			name: "keywords uppercased, identifiers and strings as written",
			in:   "select Name from Users where City = 'Paris'",
			want: "SELECT Name\nFROM Users\nWHERE City = 'Paris'\n",
		},
		{
			name: "keywords inside strings are not touched",
			in:   "select 'select from' from t",
			want: "SELECT 'select from'\nFROM t\n",
		},
		{
			name: "group by, having, order by, limit",
			in:   "select a from t group by a having a > 1 order by a desc limit 10",
			want: "SELECT a\nFROM t\nGROUP BY a\nHAVING a > 1\nORDER BY a DESC\nLIMIT 10\n",
		},
		{
			name: "plain join",
			in:   "select * from a join b on a.id = b.id",
			want: "SELECT *\nFROM a\nJOIN b ON a.id = b.id\n",
		},
		{
			name: "inner, left, right, full, cross joins",
			in:   "select * from a inner join b on x left join c on y right join d on z full join e on w cross join f",
			want: "SELECT *\nFROM a\nINNER JOIN b ON x\nLEFT JOIN c ON y\nRIGHT JOIN d ON z\nFULL JOIN e ON w\nCROSS JOIN f\n",
		},
		{
			name: "outer join breaks only before first word",
			in:   "select * from a left outer join b on x",
			want: "SELECT *\nFROM a\nLEFT OUTER JOIN b ON x\n",
		},
		{
			name: "and / or on new indented lines",
			in:   "select a from t where a = 1 and b = 2 or c is null",
			want: "SELECT a\nFROM t\nWHERE a = 1\n  AND b = 2\n  OR c IS NULL\n",
		},
		{
			name: "no space before comma, after open paren, before close paren",
			in:   "select a , b from t where x = ( 1 + 2 )",
			want: "SELECT a, b\nFROM t\nWHERE x = (1 + 2)\n",
		},
		{
			name: "function call: no space before paren",
			in:   "select count ( * ) from t",
			want: "SELECT count(*)\nFROM t\n",
		},
		{
			name: "dot: no spaces around",
			in:   "select u . id from users u",
			want: "SELECT u.id\nFROM users u\n",
		},
		{
			name: "semicolon: no space before",
			in:   "select 1 ;",
			want: "SELECT 1;\n",
		},
		{
			name: "messy whitespace collapsed",
			in:   "  select\n\ta,\n  b\nfrom   t  ",
			want: "SELECT a, b\nFROM t\n",
		},
		{
			name: "two statements",
			in:   "select 1; select 2;",
			want: "SELECT 1;\nSELECT 2;\n",
		},
		{
			name: "full example",
			in:   "select a, count(*) from users u left join orders o on u.id = o.uid where a = 1 and b = 'x' or c is null order by a desc limit 10;",
			want: "SELECT a, count(*)\n" +
				"FROM users u\n" +
				"LEFT JOIN orders o ON u.id = o.uid\n" +
				"WHERE a = 1\n" +
				"  AND b = 'x'\n" +
				"  OR c IS NULL\n" +
				"ORDER BY a DESC\n" +
				"LIMIT 10;\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			toks, err := Tokenize(tt.in)
			if err != nil {
				t.Fatalf("Tokenize(%q): unexpected error: %v", tt.in, err)
			}
			got := Format(toks)
			if got != tt.want {
				t.Errorf("Format(%q)\n got: %q\nwant: %q", tt.in, got, tt.want)
			}
		})
	}
}
