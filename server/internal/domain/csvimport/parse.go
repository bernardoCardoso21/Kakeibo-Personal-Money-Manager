package csvimport

import (
	"encoding/csv"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
)

type Row struct {
	Line        int // 1-based line in the file
	Date        time.Time
	Cents       int64 // negative leaves the source
	Description string
	Err         string // non-empty: Date and Cents are not usable
}

type Table struct {
	Mapping Mapping    // the one the rows were read with, with the cells of its header
	Columns []string   // header names, or "Column 1"… without a header
	Sample  [][]string // first 5 data rows
	Rows    []Row

	export []exportRow // one per row when the file is an export of this app
}

const MaxBytes, MaxRows = 2 << 20, 5000

var (
	ErrTooLarge    = errors.New("csvimport: file is larger than 2 MiB")
	ErrTooManyRows = errors.New("csvimport: file has more than 5000 rows")
	ErrEmpty       = errors.New("csvimport: file has no data rows")
)

const errAboveFirst = "this line is above the first transaction; check the header line"

const (
	sampleRows          = 5
	maxDescriptionRunes = 500
	maxColumns          = 100
	minYear, maxYear    = 1900, 2100
)

var errAmount = errors.New("csvimport: invalid amount")

type record struct {
	line   int
	fields []string
}

// Parse reads the data rows of text as described by m. A row that cannot be used carries its reason in Err.
func Parse(text string, m Mapping) (Table, error) {
	m.HeaderCells = nil
	text, err := clean(text)
	if err != nil {
		return Table{}, err
	}
	if err := m.Validate(); err != nil {
		return Table{}, err
	}
	// The preamble is cut before the CSV reader sees it, so a stray quote there cannot swallow the data.
	skipped, rest := 0, text
	for ; skipped < m.HeaderLine-1 && rest != ""; skipped++ {
		_, rest, _ = strings.Cut(rest, "\n")
	}
	above := m.transactions(readLines(text[:len(text)-len(rest)], m.Delimiter[0]))
	records := read(rest, m.Delimiter)
	if err := checkColumns(records); err != nil {
		return Table{}, err
	}
	for i := range records {
		records[i].line += skipped
	}
	var header []string
	if len(records) > 0 && records[0].line == m.HeaderLine {
		header = records[0].fields
		m.HeaderCells = headerCells(header)
		above = append(above, m.transactions(records[:1])...)
		records = records[1:]
	}
	if len(above)+len(records) == 0 {
		return Table{}, ErrEmpty
	}
	if len(above)+len(records) > MaxRows {
		return Table{}, ErrTooManyRows
	}
	currency := currencyColumns(header)
	shown := records
	if len(shown) == 0 {
		shown = above
		if err := checkColumns(shown); err != nil {
			return Table{}, err
		}
	}
	t := Table{Mapping: m, Columns: columnNames(header, shown), Rows: make([]Row, 0, len(above)+len(records))}
	for _, r := range shown[:min(sampleRows, len(shown))] {
		t.Sample = append(t.Sample, r.fields)
	}
	for _, r := range above {
		t.Rows = append(t.Rows, Row{Line: r.line, Err: errAboveFirst})
	}
	if isExportHeader(header) {
		t.export = make([]exportRow, len(above), cap(t.Rows))
		for _, r := range records {
			t.export = append(t.export, newExportRow(r.fields))
		}
	}
	for _, r := range records {
		row := m.row(r.fields)
		row.Line = r.line
		if row.Err == "" && !inEuros(r.fields, currency) {
			row.Err = "the amount is not in euros"
		}
		t.Rows = append(t.Rows, row)
	}
	return t, nil
}

// ParseSaved reads text with a mapping saved from an earlier file. It reports false when the file is not of
// the same kind: a wrong column could turn a balance into an amount without any error.
func ParseSaved(text string, m Mapping) (Table, bool) {
	saved := m.HeaderCells
	if m.HeaderLine > 0 {
		if m.HeaderLine = findCells(text, m); m.HeaderLine == 0 {
			return Table{}, false
		}
	}
	t, err := Parse(text, m)
	if err != nil {
		return Table{}, false
	}
	if m.HeaderLine == 0 {
		return t, t.Rows[0].Err == ""
	}
	usable := slices.ContainsFunc(t.Rows, func(r Row) bool { return r.Err == "" })
	return t, usable && sameCells(t.Mapping.HeaderCells, saved)
}

// findCells returns the line with the header cells of m, or 0. Lines are tried on their own first, so that
// a stray quote above the header cannot hide it.
func findCells(text string, m Mapping) int {
	text, err := clean(text)
	if err != nil || m.Validate() != nil || len(m.HeaderCells) == 0 {
		return 0
	}
	for _, records := range [][]record{readLines(text, m.Delimiter[0]), read(text, m.Delimiter)} {
		for _, r := range records {
			if len(r.fields) == len(m.HeaderCells) && sameCells(headerCells(r.fields), m.HeaderCells) {
				return r.line
			}
		}
	}
	return 0
}

func sameCells(a, b []string) bool { return slices.EqualFunc(a, b, strings.EqualFold) }

func headerCells(fields []string) []string {
	cells := make([]string, len(fields))
	for i, f := range fields {
		cells[i] = strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return -1
			}
			return r
		}, f))
	}
	return cells
}

// transactions returns the records that read as one.
func (m Mapping) transactions(records []record) []record {
	return slices.DeleteFunc(records, func(r record) bool { return m.row(r.fields).Err != "" })
}

func clean(text string) (string, error) {
	if len(text) > MaxBytes {
		return "", ErrTooLarge
	}
	return strings.TrimPrefix(text, "\ufeff"), nil
}

// read returns the records of text, leaving out the ones with only blank fields. A file that is not
// well-formed CSV is read line by line, so that a stray quote cannot swallow the rows after it. So is one
// with a field that holds a row after a line break: two stray quotes that pair up look like that.
// The app's own export is trusted, because its notes may hold anything.
func read(text, delimiter string) []record {
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = []rune(delimiter)[0]
	r.FieldsPerRecord = -1
	var records []record
	merged := false
	for {
		fields, err := r.Read()
		if errors.Is(err, io.EOF) {
			if merged && !slices.ContainsFunc(records, func(r record) bool { return isExportHeader(r.fields) }) {
				return readLines(text, delimiter[0])
			}
			return records
		}
		if err != nil {
			return readLines(text, delimiter[0])
		}
		merged = merged || slices.ContainsFunc(fields, func(f string) bool {
			_, after, _ := strings.Cut(f, "\n")
			return slices.ContainsFunc(readLines(after, delimiter[0]), func(r record) bool {
				return len(r.fields) > 1 && hasDate(r)
			})
		})
		if !blank(fields) {
			line, _ := r.FieldPos(0)
			records = append(records, record{line, fields})
		}
	}
}

func readLines(text string, delimiter byte) []record {
	var records []record
	for i, line := range strings.Split(text, "\n") {
		if fields := splitLine(strings.TrimSuffix(line, "\r"), delimiter); !blank(fields) {
			records = append(records, record{i + 1, fields})
		}
	}
	return records
}

// splitLine splits one line. A field is quoted only when its closing quote ends it; otherwise quotes are text.
// encoding/csv's LazyQuotes would instead keep such a field open over the following delimiters.
func splitLine(line string, delimiter byte) []string {
	var fields []string
	for {
		field, end, ok := quoted(line, delimiter)
		if !ok {
			if end = strings.IndexByte(line, delimiter); end < 0 {
				end = len(line)
			}
			field = line[:end]
		}
		fields = append(fields, field)
		if end == len(line) {
			return fields
		}
		line = line[end+1:]
	}
}

// quoted reads the quoted field at the start of s, and reports where it ends.
func quoted(s string, delimiter byte) (field string, end int, ok bool) {
	if !strings.HasPrefix(s, `"`) {
		return "", 0, false
	}
	for i := 1; i < len(s); i++ {
		if s[i] != '"' {
			continue
		}
		if i+1 < len(s) && s[i+1] == '"' {
			i++
			continue
		}
		if i+1 < len(s) && s[i+1] != delimiter {
			break
		}
		return strings.ReplaceAll(s[1:i], `""`, `"`), i + 1, true
	}
	return "", 0, false
}

func blank(fields []string) bool {
	return !slices.ContainsFunc(fields, func(f string) bool { return strings.TrimSpace(f) != "" })
}

func widest(records []record) int {
	n := 0
	for _, r := range records {
		n = max(n, len(r.fields))
	}
	return n
}

func checkColumns(records []record) error {
	if widest(records) > maxColumns {
		return &txn.ValidationError{Field: "content", Message: "must have at most 100 columns"}
	}
	return nil
}

func columnNames(header []string, records []record) []string {
	n := max(len(header), widest(records))
	names := make([]string, n)
	for i := range names {
		if i < len(header) {
			names[i] = strings.TrimSpace(header[i])
		}
		if names[i] == "" {
			names[i] = "Column " + strconv.Itoa(i+1)
		}
	}
	return names
}

func currencyColumns(header []string) []int {
	var columns []int
	for i, name := range header {
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "moeda", "currency", "divisa":
			columns = append(columns, i)
		}
	}
	return columns
}

func inEuros(fields []string, currency []int) bool {
	return !slices.ContainsFunc(currency, func(column int) bool {
		if column >= len(fields) {
			return false
		}
		c := strings.TrimSpace(fields[column])
		return c != "" && c != "€" && !strings.EqualFold(c, "EUR")
	})
}

func (m Mapping) row(fields []string) Row {
	columns := []int{m.Date, m.Description}
	if m.Amount != nil {
		columns = append(columns, *m.Amount)
	} else {
		columns = append(columns, *m.Debit, *m.Credit)
	}
	if slices.Max(columns) >= len(fields) {
		return Row{Err: "the row has too few columns"}
	}
	out := Row{Description: description(fields[m.Description])}
	date, ok := parseDate(fields[m.Date], m.DateFormat)
	if !ok {
		out.Err = "invalid date"
		return out
	}
	cents, msg := m.cents(fields)
	if msg != "" {
		out.Err = msg
		return out
	}
	out.Date, out.Cents = date, cents
	return out
}

// cents returns the signed amount of a row, or why it has none.
func (m Mapping) cents(fields []string) (int64, string) {
	var text string
	debited := false
	if m.Amount != nil {
		text = fields[*m.Amount]
	} else {
		debit, credit := m.filled(fields[*m.Debit]), m.filled(fields[*m.Credit])
		switch {
		case debit != "" && credit != "":
			return 0, "both debit and credit are filled"
		case debit != "":
			text, debited = debit, true
		case credit != "":
			text = credit
		default:
			return 0, "no amount"
		}
	}
	cents, err := ParseAmount(text, m.DecimalSep)
	if err != nil {
		return 0, "invalid amount"
	}
	if cents == 0 {
		return 0, "the amount is zero"
	}
	// Banks differ on whether a debit column is signed, so a debit is always money out.
	// A negative credit is a reversal and keeps its sign.
	if debited {
		cents = -max(cents, -cents)
	}
	return cents, ""
}

// filled returns a debit or credit cell, or "" when it holds nothing or zero, as some banks write in the unused column.
func (m Mapping) filled(cell string) string {
	cell = strings.TrimSpace(cell)
	if cents, err := ParseAmount(cell, m.DecimalSep); err == nil && cents == 0 {
		return ""
	}
	return cell
}

var currencyAndSpace = strings.NewReplacer("€", "", "EUR", "", "\u2212", "-", " ", "", "\u00a0", "", "\u202f", "", "\t", "")

// splitSign strips currency and spaces from s and takes off a leading or trailing sign.
func splitSign(s string) (digits string, negative bool) {
	s = currencyAndSpace.Replace(s)
	if rest, ok := strings.CutPrefix(s, "-"); ok {
		return rest, true
	}
	if rest, ok := strings.CutSuffix(s, "-"); ok {
		return rest, true
	}
	return strings.TrimPrefix(s, "+"), false
}

// ParseAmount reads an amount in cents. decimalSep is "," or "."; the other one may group thousands.
func ParseAmount(s, decimalSep string) (int64, error) {
	thousands := "."
	if decimalSep == "." {
		thousands = ","
	}
	s, negative := splitSign(s)
	whole, fraction, _ := strings.Cut(s, decimalSep)
	groups := strings.Split(whole, thousands)
	for i, g := range groups {
		if i > 0 && (len(g) != 3 || groups[0] == "" || len(groups[0]) > 3) {
			return 0, errAmount
		}
	}
	whole = strings.Join(groups, "")
	if whole+fraction == "" || len(fraction) > 2 && strings.Trim(fraction[2:], "0") != "" {
		return 0, errAmount
	}
	var cents int64
	for _, c := range whole + (fraction + "00")[:2] {
		if c < '0' || c > '9' {
			return 0, errAmount
		}
		cents = cents*10 + int64(c-'0')
		if cents > txn.MaxCents {
			return 0, errAmount
		}
	}
	if negative {
		cents = -cents
	}
	return cents, nil
}

// dateParts splits the date at the start of s, ignoring a time after it.
func dateParts(s string) (parts [3]string, ok bool) {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, " T"); i >= 0 {
		s = s[:i]
	}
	i := strings.IndexAny(s, "-/.")
	if i < 0 {
		return parts, false
	}
	split := strings.Split(s, s[i:i+1])
	if len(split) != 3 {
		return parts, false
	}
	return [3]string(split), true
}

func parseDate(s string, format DateFormat) (time.Time, bool) {
	p, ok := dateParts(s)
	if !ok {
		return time.Time{}, false
	}
	day, month, year := p[0], p[1], p[2]
	switch format {
	case MDY:
		day, month = month, day
	case YMD:
		year, day = day, year
	}
	if len(year) != 2 && len(year) != 4 || len(day) > 2 || len(month) > 2 {
		return time.Time{}, false
	}
	y, errY := strconv.ParseUint(year, 10, 16)
	mo, errM := strconv.ParseUint(month, 10, 8)
	d, errD := strconv.ParseUint(day, 10, 8)
	if errY != nil || errM != nil || errD != nil {
		return time.Time{}, false
	}
	if len(year) == 2 {
		y += 2000
	}
	date := time.Date(int(y), time.Month(mo), int(d), 0, 0, 0, 0, time.UTC)
	return date, y >= minYear && y <= maxYear && date.Day() == int(d) && date.Month() == time.Month(mo)
}

func description(s string) string {
	// The export prefixes a quote to cells a spreadsheet would read as a formula.
	if len(s) > 1 && s[0] == '\'' && strings.IndexByte("=+-@\t\r", s[1]) >= 0 {
		s = s[1:]
	}
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if runes := []rune(s); len(runes) > maxDescriptionRunes {
		s = strings.TrimSpace(string(runes[:maxDescriptionRunes]))
	}
	return s
}
