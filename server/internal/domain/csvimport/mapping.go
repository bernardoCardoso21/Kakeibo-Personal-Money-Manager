// Package csvimport reads bank statements exported as CSV.
package csvimport

import (
	"slices"
	"strings"
	"unicode"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
)

type DateFormat string

const (
	DMY DateFormat = "dmy"
	MDY DateFormat = "mdy"
	YMD DateFormat = "ymd"
)

// Mapping says where a file keeps its data. Columns are 0-based. Either Amount is set, or both Debit and Credit are.
type Mapping struct {
	Delimiter   string   // "," ";" or "\t"
	HeaderLine  int      // 1-based line of the header; 0 when the file has none
	HeaderCells []string // the header as Parse read it, to recognise another file of the same kind
	Date        int
	DateFormat  DateFormat
	Description int
	DecimalSep  string // "," or "."
	Amount      *int
	Debit       *int
	Credit      *int
}

// Validate returns a *txn.ValidationError naming the first bad field.
func (m Mapping) Validate() error {
	invalid := func(field, msg string) error {
		return &txn.ValidationError{Field: "mapping." + field, Message: msg}
	}
	negative := func(column *int) bool { return column != nil && *column < 0 }
	const notNegative = "must not be negative"
	switch {
	case m.Delimiter != "," && m.Delimiter != ";" && m.Delimiter != "\t":
		return invalid("delimiter", "must be a comma, a semicolon or a tab")
	case m.HeaderLine < 0:
		return invalid("headerLine", notNegative)
	case m.Date < 0:
		return invalid("dateColumn", notNegative)
	case m.DateFormat != DMY && m.DateFormat != MDY && m.DateFormat != YMD:
		return invalid("dateFormat", "must be dmy, mdy or ymd")
	case m.Description < 0:
		return invalid("descriptionColumn", notNegative)
	case m.DecimalSep != "," && m.DecimalSep != ".":
		return invalid("decimalSeparator", "must be a comma or a point")
	case m.Amount != nil && (m.Debit != nil || m.Credit != nil):
		return invalid("amountColumn", "cannot be combined with debit and credit columns")
	case m.Amount == nil && m.Debit == nil && m.Credit == nil:
		return invalid("amountColumn", "is required without debit and credit columns")
	case negative(m.Amount):
		return invalid("amountColumn", notNegative)
	case m.Amount == nil && m.Debit == nil:
		return invalid("debitColumn", "is required with a credit column")
	case m.Amount == nil && m.Credit == nil:
		return invalid("creditColumn", "is required with a debit column")
	case negative(m.Debit):
		return invalid("debitColumn", notNegative)
	case negative(m.Credit):
		return invalid("creditColumn", notNegative)
	case len(m.HeaderCells) > maxColumns:
		return invalid("headerCells", "must have at most 100 items")
	case slices.ContainsFunc(m.HeaderCells, func(c string) bool { return strings.ContainsFunc(c, unicode.IsControl) }):
		return invalid("headerCells", "must not contain control characters")
	}
	return nil
}

var delimiters = []string{";", "\t", ","}

// Detect guesses the mapping of a file. The guess always passes Validate but may need correcting.
func Detect(text string) (Mapping, error) {
	text, err := clean(text)
	if err != nil {
		return Mapping{}, err
	}
	// Nothing but separators is no data, whichever delimiter is tried.
	if strings.Trim(text, " \t\r\n;,") == "" {
		return Mapping{}, ErrEmpty
	}
	delimiter, records, width := split(text)
	if len(records) == 0 {
		return Mapping{}, ErrEmpty
	}
	if err := checkColumns(records); err != nil {
		return Mapping{}, err
	}
	m := Mapping{Delimiter: delimiter}
	header, data := findHeader(records, width)
	if header != nil {
		m.HeaderLine = header.line
	}
	g := newGuess(header, data, width)
	width = len(g.names)
	m.Date = g.date()
	m.DateFormat = dateOrder(g.values(m.Date))
	m.Amount, m.Debit, m.Credit = g.money(m.Date)
	var amounts []string
	for _, column := range []*int{m.Amount, m.Debit, m.Credit} {
		if column != nil {
			if *column < width {
				g.used[*column] = true
			}
			amounts = append(amounts, g.values(*column)...)
		}
	}
	m.Description = g.description(m.Date)
	m.DecimalSep = decimalSeparator(amounts, delimiter)
	return m, nil
}

// split picks the delimiter that gives the most dated rows of one width, then the most rows of one width.
func split(text string) (delimiter string, records []record, width int) {
	var best [3]int
	for _, d := range delimiters {
		rs := read(text, d)
		if len(rs) == 0 {
			continue
		}
		all, dated := map[int]int{}, map[int]int{}
		for _, r := range rs {
			all[len(r.fields)]++
			if hasDate(r) {
				dated[len(r.fields)]++
			}
		}
		for n := range all {
			if n < 2 {
				continue
			}
			score := [3]int{dated[n], all[n], n}
			if slices.Compare(score[:], best[:]) > 0 {
				best, delimiter, records, width = score, d, rs, n
			}
		}
		if delimiter == "" && records == nil {
			records, width = rs, 1
		}
	}
	if delimiter == "" {
		delimiter = delimiters[0]
	}
	return delimiter, records, width
}

func hasDate(r record) bool {
	return slices.ContainsFunc(r.fields, isDate)
}

func isDate(s string) bool {
	for _, f := range []DateFormat{DMY, MDY, YMD} {
		if _, ok := parseDate(s, f); ok {
			return true
		}
	}
	return false
}

// findHeader takes the header to be the line before the first dated row as wide as the table,
// which passes over dates in the preamble.
func findHeader(records []record, width int) (header *record, data []record) {
	first := slices.IndexFunc(records, func(r record) bool { return len(r.fields) == width && hasDate(r) })
	switch {
	case first == 0:
		return nil, records
	case first > 0:
		if h := records[first-1]; len(h.fields) > 1 && !hasDate(h) {
			return &h, records[first:]
		}
		return nil, records[first:]
	}
	i := max(0, slices.IndexFunc(records, func(r record) bool { return len(r.fields) == width }))
	return &records[i], records[i+1:]
}

type guess struct {
	names []string // folded header names
	data  []record
	used  []bool
}

func newGuess(header *record, data []record, width int) *guess {
	if header != nil {
		width = max(width, len(header.fields))
	}
	g := &guess{names: make([]string, width), data: data, used: make([]bool, width)}
	if header != nil {
		for i, name := range header.fields {
			g.names[i] = fold(name)
		}
	}
	return g
}

var accents = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
	"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c",
)

func fold(s string) string {
	// Dropping combining marks covers decomposed accents.
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, accents.Replace(strings.ToLower(s)))
}

func (g *guess) values(column int) []string {
	var out []string
	for _, r := range g.data {
		if column < len(r.fields) && strings.TrimSpace(r.fields[column]) != "" {
			out = append(out, r.fields[column])
		}
	}
	return out
}

func containsAny(s string, words ...string) bool {
	return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(s, w) })
}

func isDateName(name string) bool { return containsAny(name, "data", "date") }

func isBalanceName(name string) bool { return containsAny(name, "saldo", "balance") }

// named returns the first unused column whose header has one of the words, trying the words in order.
func (g *guess) named(accept func(name string) bool, words ...string) *int {
	for _, w := range words {
		for i, name := range g.names {
			if !g.used[i] && strings.Contains(name, w) && accept(name) {
				return &i
			}
		}
	}
	return nil
}

func (g *guess) date() int {
	column := g.named(func(string) bool { return true }, "data", "date")
	if column == nil {
		best, found := 0, 0
		for i := range g.names {
			n := 0
			for _, v := range g.values(i) {
				if isDate(v) {
					n++
				}
			}
			if n > found {
				best, found = i, n
			}
		}
		column = &best
	}
	g.used[*column] = true
	return *column
}

// money returns either a signed amount column or a debit and credit pair.
func (g *guess) money(date int) (amount, debit, credit *int) {
	isMoney := func(name string) bool { return !isDateName(name) && !isBalanceName(name) }
	// A header naming both debit and credit is one signed column.
	oneSided := func(name string) bool { return containsAny(name, "debit") != containsAny(name, "credit") }
	signed := func(name string) bool { return isMoney(name) && !oneSided(name) }
	if amount = g.named(signed, "valor", "montante", "amount", "importancia"); amount != nil {
		return amount, nil, nil
	}
	sided := func(name string) bool { return isMoney(name) && oneSided(name) }
	debit, credit = g.named(sided, "debit"), g.named(sided, "credit")
	if debit != nil && credit != nil {
		return nil, debit, credit
	}
	return g.amountByContent(date), nil, nil
}

// amountByContent prefers a column with decimals, which reference numbers lack; the first one, since balances come last.
func (g *guess) amountByContent(date int) *int {
	var whole *int
	for i, name := range g.names {
		if g.used[i] || isBalanceName(name) {
			continue
		}
		values := g.values(i)
		if !slices.ContainsFunc(values, isAmount) {
			continue
		}
		if slices.ContainsFunc(values, func(v string) bool { return strings.ContainsAny(v, ",.") }) {
			return &i
		}
		if whole == nil {
			whole = &i
		}
	}
	if whole != nil {
		return whole
	}
	fallback := len(g.names) - 1
	if fallback == date {
		fallback++
	}
	return &fallback
}

func isAmount(s string) bool {
	_, errComma := ParseAmount(s, ",")
	_, errPoint := ParseAmount(s, ".")
	return errComma == nil || errPoint == nil
}

// description falls back to the column with the most letters.
func (g *guess) description(date int) int {
	free := func(name string) bool { return !isDateName(name) && !isBalanceName(name) }
	if column := g.named(free, "descri", "movimento", "details", "note"); column != nil {
		return *column
	}
	best, found := -1, -1
	for i := range g.names {
		if g.used[i] {
			continue
		}
		n := 0
		for _, v := range g.values(i) {
			for _, r := range v {
				if unicode.IsLetter(r) {
					n++
				}
			}
		}
		if n > found {
			best, found = i, n
		}
	}
	if best < 0 {
		return date
	}
	return best
}

// dateOrder assumes day before month unless some date only reads the other way round.
func dateOrder(values []string) DateFormat {
	format := DMY
	for _, v := range values {
		p, ok := dateParts(v)
		if !ok {
			continue
		}
		if _, ymd := parseDate(v, YMD); ymd && len(p[0]) == 4 {
			return YMD
		}
		_, dmy := parseDate(v, DMY)
		if _, mdy := parseDate(v, MDY); mdy && !dmy {
			format = MDY
		}
	}
	return format
}

// decimalSeparator reads it off the amounts: one or two final digits mark it, three mark a thousands separator.
func decimalSeparator(amounts []string, delimiter string) string {
	votes := map[string]int{}
	for _, a := range amounts {
		a, _ = splitSign(a)
		i := strings.LastIndexAny(a, ",.")
		if i < 0 {
			continue
		}
		sep, other := a[i:i+1], ","
		if sep == "," {
			other = "."
		}
		switch len(a) - i - 1 {
		case 1, 2:
			votes[sep] += len(amounts)
		case 3:
			votes[other]++
		}
	}
	switch {
	case votes[","] > votes["."]:
		return ","
	case votes["."] > votes[","]:
		return "."
	case delimiter == ",":
		return "."
	}
	return ","
}
