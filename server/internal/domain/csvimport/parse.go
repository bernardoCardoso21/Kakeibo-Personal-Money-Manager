package csvimport

import (
	"encoding/csv"
	"errors"
	"fmt"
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
	Columns []string   // header names, or "Column 1"… without a header
	Sample  [][]string // first 5 data rows
	Rows    []Row
}

const MaxBytes, MaxRows = 2 << 20, 5000

var (
	ErrTooLarge    = errors.New("csvimport: file is larger than 2 MiB")
	ErrTooManyRows = errors.New("csvimport: file has more than 5000 rows")
	ErrEmpty       = errors.New("csvimport: file has no data rows")
)

const (
	sampleRows          = 5
	maxDescriptionRunes = 500
)

var errAmount = errors.New("csvimport: invalid amount")

type record struct {
	line   int
	fields []string
}

// Parse reads the data rows of text as described by m. A row that cannot be used carries its reason in Err.
func Parse(text string, m Mapping) (Table, error) {
	text, err := clean(text)
	if err != nil {
		return Table{}, err
	}
	if err := m.Validate(); err != nil {
		return Table{}, err
	}
	// The preamble is cut before the CSV reader sees it, so a stray quote there cannot swallow the data.
	skipped := 0
	for ; skipped < m.HeaderLine-1 && text != ""; skipped++ {
		_, text, _ = strings.Cut(text, "\n")
	}
	records, err := read(text, m.Delimiter)
	if err != nil {
		return Table{}, err
	}
	var header []string
	if len(records) > 0 && records[0].line+skipped == m.HeaderLine {
		header, records = records[0].fields, records[1:]
	}
	if len(records) == 0 {
		return Table{}, ErrEmpty
	}
	if len(records) > MaxRows {
		return Table{}, ErrTooManyRows
	}
	t := Table{Columns: columnNames(header, records), Rows: make([]Row, len(records))}
	for i, r := range records {
		if i < sampleRows {
			t.Sample = append(t.Sample, r.fields)
		}
		t.Rows[i] = m.row(r.fields)
		t.Rows[i].Line = r.line + skipped
	}
	return t, nil
}

func clean(text string) (string, error) {
	if len(text) > MaxBytes {
		return "", ErrTooLarge
	}
	return strings.TrimPrefix(text, "\ufeff"), nil
}

// read returns the records of text, leaving out the ones with only blank fields.
func read(text, delimiter string) ([]record, error) {
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = []rune(delimiter)[0]
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	var records []record
	for {
		fields, err := r.Read()
		if errors.Is(err, io.EOF) {
			return records, nil
		}
		if err != nil {
			return nil, fmt.Errorf("csvimport: %w", err)
		}
		if slices.ContainsFunc(fields, func(f string) bool { return strings.TrimSpace(f) != "" }) {
			line, _ := r.FieldPos(0)
			records = append(records, record{line, fields})
		}
	}
}

func columnNames(header []string, records []record) []string {
	n := len(header)
	if header == nil {
		for _, r := range records {
			n = max(n, len(r.fields))
		}
	}
	names := make([]string, n)
	for i := range names {
		if header != nil {
			names[i] = strings.TrimSpace(header[i])
		}
		if names[i] == "" {
			names[i] = "Column " + strconv.Itoa(i+1)
		}
	}
	return names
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
	sign := int64(0)
	if m.Amount != nil {
		text = fields[*m.Amount]
	} else {
		debit, credit := m.filled(fields[*m.Debit]), m.filled(fields[*m.Credit])
		switch {
		case debit != "" && credit != "":
			return 0, "both debit and credit are filled"
		case debit != "":
			text, sign = debit, -1
		case credit != "":
			text, sign = credit, 1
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
	// Banks differ on whether a debit column is signed, so the column alone decides the direction.
	if sign != 0 {
		cents = sign * max(cents, -cents)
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
	return date, date.Day() == int(d) && date.Month() == time.Month(mo)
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
