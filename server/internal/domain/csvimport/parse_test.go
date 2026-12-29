package csvimport_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/csvimport"
)

func ptr[T any](v T) *T { return &v }

func signed() csvimport.Mapping {
	return csvimport.Mapping{
		Delimiter: ";", HeaderLine: 1, Date: 0, DateFormat: csvimport.DMY,
		Description: 1, DecimalSep: ",", Amount: ptr(2),
	}
}

func pair() csvimport.Mapping {
	m := signed()
	m.Amount, m.Debit, m.Credit = nil, ptr(2), ptr(3)
	return m
}

func parse(t *testing.T, text string, m csvimport.Mapping) csvimport.Table {
	t.Helper()
	table, err := csvimport.Parse(text, m)
	if err != nil {
		t.Fatalf("Parse(%q): %v", text, err)
	}
	return table
}

func TestParseAmount(t *testing.T) {
	ok := []struct {
		in, sep string
		want    int64
	}{
		{"-34,20", ",", -3420},
		{"1.234,56", ",", 123456},
		{"1.234", ",", 123400},
		{"1,234.5", ".", 123450},
		{"1 234,56 €", ",", 123456},
		{"1\u00a0234,56\u00a0€", ",", 123456},
		{"EUR 12,00", ",", 1200},
		{"\u22125,00", ",", -500},
		{"5,00-", ",", -500},
		{"12,500", ",", 1250},
		{"+7,05", ",", 705},
		{"10000000000000,00", ",", 1_000_000_000_000_000},
	}
	for _, tc := range ok {
		got, err := csvimport.ParseAmount(tc.in, tc.sep)
		if err != nil || got != tc.want {
			t.Errorf("ParseAmount(%q, %q) = %d, %v; want %d", tc.in, tc.sep, got, err, tc.want)
		}
	}
	bad := []string{
		"12,345", "1,2,3", "abc", "", "10000000000000,01", "99999999999999999999",
		"1.5", "1.23,00", "-5,00-", "--5", "€", "1e3",
	}
	for _, in := range bad {
		if got, err := csvimport.ParseAmount(in, ","); err == nil {
			t.Errorf("ParseAmount(%q) = %d, want an error", in, got)
		}
	}
}

func TestParseSignedColumn(t *testing.T) {
	text := "Data;Descritivo;Valor\n" +
		"23-12-2026;a;-34,20\n" +
		"23/12/2026;b;10,00\n" +
		"23.12.26;c;1,00\n" +
		"23-12-2026 10:15;d;1,00\n" +
		"31-02-2026;e;1,00\n" +
		"23-12/2026;f;1,00\n"
	table := parse(t, text, signed())
	if want := []string{"Data", "Descritivo", "Valor"}; !slices.Equal(table.Columns, want) {
		t.Errorf("Columns = %q, want %q", table.Columns, want)
	}
	if len(table.Rows) != 6 || len(table.Sample) != 5 {
		t.Fatalf("got %d rows and %d sample rows, want 6 and 5", len(table.Rows), len(table.Sample))
	}
	want := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	for _, r := range table.Rows[:4] {
		if r.Err != "" || !r.Date.Equal(want) {
			t.Errorf("line %d: date = %v, err = %q; want %v", r.Line, r.Date, r.Err, want)
		}
	}
	if r := table.Rows[0]; r.Cents != -3420 || r.Line != 2 || r.Description != "a" {
		t.Errorf("first row = %+v", r)
	}
	for _, r := range table.Rows[4:] {
		if r.Err == "" {
			t.Errorf("line %d: want an error row, got %+v", r.Line, r)
		}
	}
}

func TestParseDateFormats(t *testing.T) {
	want := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)
	for format, in := range map[csvimport.DateFormat]string{
		csvimport.DMY: "4/3/2026", csvimport.MDY: "3/4/2026", csvimport.YMD: "2026-03-04T09:00:00",
	} {
		m := signed()
		m.HeaderLine, m.DateFormat = 0, format
		r := parse(t, in+";x;1,00", m).Rows[0]
		if r.Err != "" || !r.Date.Equal(want) {
			t.Errorf("%s %q: date = %v, err = %q", format, in, r.Date, r.Err)
		}
	}
}

func TestParseDebitCredit(t *testing.T) {
	text := "Data;Descritivo;Debito;Credito\n" +
		"23-12-2026;a;10,00;\n" +
		"23-12-2026;b;-10,00;\n" +
		"23-12-2026;c;;10,00\n" +
		"23-12-2026;d;10,00;10,00\n" +
		"23-12-2026;e;;\n"
	rows := parse(t, text, pair()).Rows
	for i, want := range []int64{-1000, -1000, 1000} {
		if rows[i].Err != "" || rows[i].Cents != want {
			t.Errorf("line %d: cents = %d, err = %q; want %d", rows[i].Line, rows[i].Cents, rows[i].Err, want)
		}
	}
	for _, r := range rows[3:] {
		if r.Err == "" {
			t.Errorf("line %d: want an error row, got %+v", r.Line, r)
		}
	}
}

func TestParseBadRowsKeepTheirLine(t *testing.T) {
	text := "Data;Descritivo;Valor\n" +
		"23-12-2026;\"two\nlines\";1,00\n" +
		"23-12-2026;zero;0,00\n" +
		"23-12-2026;short\n"
	rows := parse(t, text, signed()).Rows
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(rows))
	}
	if rows[0].Description != "two lines" || rows[0].Line != 2 {
		t.Errorf("first row = %+v", rows[0])
	}
	for i, line := range []int{4, 5} {
		if r := rows[i+1]; r.Err == "" || r.Line != line {
			t.Errorf("row %d = %+v, want an error on line %d", i+1, r, line)
		}
	}
}

func TestParsePreambleAndBlankLines(t *testing.T) {
	text := "Conta \"à ordem\nNIB;123\n\nData;Descritivo;Valor\r\n\r\n23-12-2026;\"a;b\";1,00\r\n;;\r\n"
	m := signed()
	m.HeaderLine = 4
	table := parse(t, text, m)
	if len(table.Rows) != 1 || table.Rows[0].Line != 6 || table.Rows[0].Description != "a;b" {
		t.Errorf("rows = %+v", table.Rows)
	}
	if table.Columns[0] != "Data" {
		t.Errorf("Columns = %q", table.Columns)
	}
}

func TestParseWithoutHeader(t *testing.T) {
	m := signed()
	m.HeaderLine = 0
	table := parse(t, "\ufeff23-12-2026;a;1,00\n23-12-2026;b;2,00;extra", m)
	if want := []string{"Column 1", "Column 2", "Column 3", "Column 4"}; !slices.Equal(table.Columns, want) {
		t.Errorf("Columns = %q, want %q", table.Columns, want)
	}
	if r := table.Rows[0]; r.Err != "" || r.Line != 1 {
		t.Errorf("first row = %+v", r)
	}
}

func TestParseCleansDescriptions(t *testing.T) {
	long := strings.Repeat("é", 501)
	cases := map[string]string{
		"  MB   WAY \t Ana ": "MB WAY Ana",
		"a\x00b\x07c":        "abc",
		"'=SUM":              "=SUM",
		"'+351":              "+351",
		"'-x":                "-x",
		"'@x":                "@x",
		"'\tx":               "x",
		"'quoted'":           "'quoted'",
		long:                 long[:1000],
	}
	for in, want := range cases {
		m := signed()
		m.HeaderLine = 0
		got := parse(t, "23-12-2026;\""+in+"\";1,00", m).Rows[0].Description
		if got != want {
			t.Errorf("description of %q = %q, want %q", in, got, want)
		}
	}
}

func TestParseLimits(t *testing.T) {
	header := "Data;Descritivo;Valor\n"
	row := "23-12-2026;a;1,00\n"
	if got := len(parse(t, header+strings.Repeat(row, csvimport.MaxRows), signed()).Rows); got != csvimport.MaxRows {
		t.Errorf("got %d rows, want %d", got, csvimport.MaxRows)
	}
	cases := []struct {
		name, text string
		want       error
	}{
		{"too many rows", header + strings.Repeat(row, csvimport.MaxRows+1), csvimport.ErrTooManyRows},
		{"too large", strings.Repeat("a", csvimport.MaxBytes+1), csvimport.ErrTooLarge},
		{"header only", header, csvimport.ErrEmpty},
		{"empty", "", csvimport.ErrEmpty},
	}
	for _, tc := range cases {
		if _, err := csvimport.Parse(tc.text, signed()); !errors.Is(err, tc.want) {
			t.Errorf("%s: error = %v, want %v", tc.name, err, tc.want)
		}
	}
}

func TestParseDebitCreditZeroCountsAsEmpty(t *testing.T) {
	cases := []struct {
		debit, credit string
		want          int64 // 0: an error row
	}{
		{"10,00", "0,00", -1000},
		{"0,00", "10,00", 1000},
		{"0", "-10,00", -1000},
		{"0,00", "0,00", 0},
		{"0,00", "", 0},
		{"", "0,00", 0},
		{"abc", "0,00", 0},
		{"10,00", "abc", 0},
	}
	for _, tc := range cases {
		r := parse(t, "Data;Descritivo;Debito;Credito\n23-12-2026;a;"+tc.debit+";"+tc.credit, pair()).Rows[0]
		if r.Cents != tc.want || (r.Err != "") != (tc.want == 0) {
			t.Errorf("debit %q, credit %q: cents = %d, err = %q; want %d", tc.debit, tc.credit, r.Cents, r.Err, tc.want)
		}
	}
}

func TestParseNegativeCreditIsAReversal(t *testing.T) {
	r := parse(t, "Data;Descritivo;Debito;Credito\n23-12-2026;a;;-10,00", pair()).Rows[0]
	if r.Err != "" || r.Cents != -1000 {
		t.Errorf("cents = %d, err = %q; want -1000", r.Cents, r.Err)
	}
}

func TestParseStrayQuoteStaysOnItsLine(t *testing.T) {
	cases := []struct{ name, first, want string }{
		{"text after the closing quote", `"BAR" X`, `"BAR" X`},
		{"never closed", `"BAR X`, `"BAR X`},
		{"bare quote", `BAR "X"`, `BAR "X"`},
	}
	for _, tc := range cases {
		text := "Data;Descritivo;Valor\r\n" +
			"23-12-2026;" + tc.first + ";-1,00\r\n" +
			"22-12-2026;\"a;b\";-2,00\r\n" +
			"\r\n" +
			"21-12-2026;\"say \"\"hi\"\"\";-3,00\r\n"
		rows := parse(t, text, signed()).Rows
		if len(rows) != 3 {
			t.Fatalf("%s: rows = %+v, want 3", tc.name, rows)
		}
		for i, want := range []struct {
			line  int
			cents int64
			desc  string
		}{{2, -100, tc.want}, {3, -200, "a;b"}, {5, -300, `say "hi"`}} {
			r := rows[i]
			if r.Err != "" || r.Line != want.line || r.Cents != want.cents || r.Description != want.desc {
				t.Errorf("%s: row %d = %+v, want %+v", tc.name, i, r, want)
			}
		}
	}
}

func TestParseColumnsCoverTheWidestRow(t *testing.T) {
	table := parse(t, "Data;Descritivo;Valor\n23-12-2026;a;1,00\n23-12-2026;b;1,00;x;y", signed())
	if want := []string{"Data", "Descritivo", "Valor", "Column 4", "Column 5"}; !slices.Equal(table.Columns, want) {
		t.Errorf("Columns = %q, want %q", table.Columns, want)
	}
}

func TestParseYearRange(t *testing.T) {
	m := signed()
	m.HeaderLine = 0
	for date, ok := range map[string]bool{
		"31-12-1899": false, "01-01-1900": true, "31-12-2100": true, "01-01-2101": false, "01-01-0026": false,
	} {
		if r := parse(t, date+";a;1,00", m).Rows[0]; (r.Err == "") != ok {
			t.Errorf("%s: err = %q, want usable = %v", date, r.Err, ok)
		}
	}
}

func TestParseStrayQuotesThatPairUp(t *testing.T) {
	text := "Data;Descritivo;Valor\r\n" +
		"23-12-2026;\"RENDA;-650,00\r\n" +
		"22-12-2026;CAFE;-1,00\r\n" +
		"21-12-2026;PAO;-2,00\r\n" +
		"20-12-2026;BAR\";-30,00\r\n"
	for name, tc := range map[string]string{
		"pair in one field":        text,
		"with a closing delimiter": strings.Replace(text, `BAR"`, `"BAR`, 1),
		"quoted last field": "Data;Valor;Descritivo\r\n23-12-2026;-650,00;\"RENDA\r\n" +
			"22-12-2026;-1,00;CAFE\r\n21-12-2026;-2,00;PAO\r\n20-12-2026;-30,00;BAR\"\r\n",
	} {
		m, err := csvimport.Detect(tc)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var got []int64
		for _, r := range parse(t, tc, m).Rows {
			got = append(got, r.Cents)
		}
		if want := []int64{-65000, -100, -200, -3000}; !slices.Equal(got, want) {
			t.Errorf("%s: cents = %v, want %v", name, got, want)
		}
	}
}

func TestParseKeepsQuotedDelimitersAndLineBreaksApart(t *testing.T) {
	rows := parse(t, "Data;Descritivo;Valor\n23-12-2026;\"two\nlines\";-1,00\n22-12-2026;\"a;b\";-2,00\n", signed()).Rows
	if len(rows) != 2 || rows[0].Description != "two lines" || rows[1].Description != "a;b" {
		t.Errorf("rows = %+v", rows)
	}
}

func TestParseKeepsQuotedFieldWithDelimiterAndLineBreak(t *testing.T) {
	for name, field := range map[string]string{
		"delimiter first":  "\"Rua X; 12\nLisboa\"",
		"line break first": "\"Rua X\n12; Lisboa\"",
	} {
		rows := parse(t, "Data;Descritivo;Valor\n23-12-2026;"+field+";-5,00\n22-12-2026;b;-2,00\n", signed()).Rows
		if len(rows) != 2 || rows[0].Cents != -500 || rows[0].Err != "" || rows[1].Cents != -200 {
			t.Errorf("%s: rows = %+v", name, rows)
		}
	}
}

func TestParseOtherCurrencies(t *testing.T) {
	const notEuros = "the amount is not in euros"
	for name, tc := range map[string]struct{ header, cell, want string }{
		"USD":            {"Moeda", "USD", notEuros},
		"JPY":            {"currency", "JPY", notEuros},
		"padded":         {" DIVISA ", " GBP ", notEuros},
		"EUR":            {"Moeda", "EUR", ""},
		"lower-case":     {"Currency", " eur ", ""},
		"euro sign":      {"Divisa", "€", ""},
		"empty":          {"Moeda", " ", ""},
		"another column": {"Pais", "USD", ""},
		"part of a name": {"Moeda original", "USD", ""},
	} {
		text := "Data;Descritivo;Valor;" + tc.header + "\n23-12-2026;a;-500;" + tc.cell + "\n22-12-2026;b;-1,00;EUR\n21-12-2026;c;-1,00\n"
		rows := parse(t, text, signed()).Rows
		if rows[0].Err != tc.want || rows[0].Line != 2 || rows[1].Err != "" || rows[2].Err != "" {
			t.Errorf("%s: rows = %+v, want error %q on the first", name, rows, tc.want)
		}
	}
	if r := parse(t, "Data;Descritivo;Valor\n23-12-2026;USD;-5,00\n", signed()).Rows[0]; r.Err != "" {
		t.Errorf("without a currency column: %+v", r)
	}
}

func TestParseReportsTransactionsAboveTheHeader(t *testing.T) {
	const above = "this line is above the first transaction; check the header line"
	text := "Conta \"1\n23-12-2026;USD;-1,00\nSaldo;x;5,00\n22-12-2026;b;-2,00\n21-12-2026;c;-3,00\n"
	m := signed()
	m.HeaderLine = 4
	rows := parse(t, text, m).Rows
	if len(rows) != 3 || rows[0].Line != 2 || rows[0].Err != above || rows[1].Line != 4 || rows[1].Err != above ||
		rows[2].Line != 5 || rows[2].Err != "" {
		t.Errorf("rows = %+v", rows)
	}

	header := "x;y;z\n"
	full := strings.Repeat("23-12-2026;a;1,00\n", csvimport.MaxRows)
	m.HeaderLine = 2
	if _, err := csvimport.Parse("23-12-2026;a;1,00\n"+header+full, m); !errors.Is(err, csvimport.ErrTooManyRows) {
		t.Errorf("error = %v, want ErrTooManyRows", err)
	}
}
