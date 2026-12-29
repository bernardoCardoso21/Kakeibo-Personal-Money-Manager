package csvimport_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/csvimport"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
)

func wantField(t *testing.T, err error, field string) {
	t.Helper()
	var ve *txn.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("error = %v, want *txn.ValidationError on %q", err, field)
	}
	if ve.Field != field {
		t.Errorf("field = %q (%s), want %q", ve.Field, ve.Message, field)
	}
}

func TestValidate(t *testing.T) {
	for _, m := range []csvimport.Mapping{signed(), pair()} {
		if err := m.Validate(); err != nil {
			t.Errorf("Validate(%+v) = %v", m, err)
		}
	}
	cases := []struct {
		field  string
		change func(*csvimport.Mapping)
	}{
		{"mapping.delimiter", func(m *csvimport.Mapping) { m.Delimiter = "|" }},
		{"mapping.headerLine", func(m *csvimport.Mapping) { m.HeaderLine = -1 }},
		{"mapping.dateColumn", func(m *csvimport.Mapping) { m.Date = -1 }},
		{"mapping.dateFormat", func(m *csvimport.Mapping) { m.DateFormat = "ydm" }},
		{"mapping.descriptionColumn", func(m *csvimport.Mapping) { m.Description = -1 }},
		{"mapping.decimalSeparator", func(m *csvimport.Mapping) { m.DecimalSep = "" }},
		{"mapping.amountColumn", func(m *csvimport.Mapping) { m.Amount = nil }},
		{"mapping.amountColumn", func(m *csvimport.Mapping) { m.Amount = ptr(-1) }},
		{"mapping.amountColumn", func(m *csvimport.Mapping) { m.Debit = ptr(3) }},
		{"mapping.creditColumn", func(m *csvimport.Mapping) { m.Amount, m.Debit = nil, ptr(2) }},
		{"mapping.debitColumn", func(m *csvimport.Mapping) { m.Amount, m.Credit = nil, ptr(2) }},
		{"mapping.debitColumn", func(m *csvimport.Mapping) { m.Amount, m.Debit, m.Credit = nil, ptr(-1), ptr(2) }},
		{"mapping.creditColumn", func(m *csvimport.Mapping) { m.Amount, m.Debit, m.Credit = nil, ptr(1), ptr(-1) }},
	}
	for _, tc := range cases {
		m := signed()
		tc.change(&m)
		wantField(t, m.Validate(), tc.field)
		_, err := csvimport.Parse("23-12-2026;a;1,00", m)
		wantField(t, err, tc.field)
	}
}

const semicolonFile = "Banco Inventado\n" +
	"Conta;0001 2345\n" +
	"Titular;Ana Exemplo\n" +
	"Data de consulta;26-12-2026\n" +
	"Saldo disponivel;1.000,00 EUR\n" +
	"\n" +
	"Data;Descritivo;Valor;Saldo\n" +
	"23-12-2026;COMPRA MERCADO;-34,20;1.000,00\n" +
	"22-12-2026;TRF ORDENADO;1.200,00;1.034,20\n"

func TestDetect(t *testing.T) {
	cases := []struct {
		name, text string
		want       csvimport.Mapping
	}{
		{"semicolon with preamble", semicolonFile, csvimport.Mapping{
			Delimiter: ";", HeaderLine: 7, Date: 0, DateFormat: csvimport.DMY,
			Description: 1, DecimalSep: ",", Amount: ptr(2),
		}},
		{"comma with ISO dates", "\ufeffdate,description,amount\n2026-12-23,Groceries,-34.20\n2026-12-22,\"Pay, December\",1200.00\n", csvimport.Mapping{
			Delimiter: ",", HeaderLine: 1, Date: 0, DateFormat: csvimport.YMD,
			Description: 1, DecimalSep: ".", Amount: ptr(2),
		}},
		{"tab with debit and credit", "Data Mov.\tData Valor\tDescrição\tDébito\tCrédito\tSaldo\n" +
			"23-12-2026\t23-12-2026\tCOMPRA\t34,20\t\t965,80\n" +
			"22-12-2026\t22-12-2026\tORDENADO\t\t1.200,00\t1.000,00\n", csvimport.Mapping{
			Delimiter: "\t", HeaderLine: 1, Date: 0, DateFormat: csvimport.DMY,
			Description: 2, DecimalSep: ",", Debit: ptr(3), Credit: ptr(4),
		}},
		{"signed column preferred to a pair", "Data valor;Movimento;Débito;Crédito;Montante\n" +
			"23-12-2026;COMPRA;34,20;;-34,20\n", csvimport.Mapping{
			Delimiter: ";", HeaderLine: 1, Date: 0, DateFormat: csvimport.DMY,
			Description: 1, DecimalSep: ",", Amount: ptr(4),
		}},
		{"balance before the amount", "Data;Saldo;Importância;Notes\n23-12-2026;10,00;-1,00;x\n", csvimport.Mapping{
			Delimiter: ";", HeaderLine: 1, Date: 0, DateFormat: csvimport.DMY,
			Description: 3, DecimalSep: ",", Amount: ptr(2),
		}},
		{"unknown headers", "um;dois;tres;quatro\n1001;CAFE CENTRAL;23-12-2026;-1,20\n", csvimport.Mapping{
			Delimiter: ";", HeaderLine: 1, Date: 2, DateFormat: csvimport.DMY,
			Description: 1, DecimalSep: ",", Amount: ptr(3),
		}},
		{"no header", "2026/12/23,CAFE,-1.20\n2026/12/22,PAO,-0.90\n", csvimport.Mapping{
			Delimiter: ",", HeaderLine: 0, Date: 0, DateFormat: csvimport.YMD,
			Description: 1, DecimalSep: ".", Amount: ptr(2),
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := csvimport.Detect(tc.text)
			if err != nil {
				t.Fatalf("Detect: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Detect = %s, want %s", show(got), show(tc.want))
			}
			table := parse(t, tc.text, got)
			for _, r := range table.Rows {
				if r.Err != "" {
					t.Errorf("line %d: %s", r.Line, r.Err)
				}
			}
		})
	}
}

func TestDetectDateOrder(t *testing.T) {
	cases := map[string]csvimport.DateFormat{
		"date;details;amount\n03/04/2026;a;1,00\n":                    csvimport.DMY,
		"date;details;amount\n03/04/2026;a;1,00\n12/25/2026;b;1,00\n": csvimport.MDY,
	}
	for text, want := range cases {
		got, err := csvimport.Detect(text)
		if err != nil || got.DateFormat != want {
			t.Errorf("Detect(%q) date format = %q, %v; want %q", text, got.DateFormat, err, want)
		}
	}
}

func TestDetectAlwaysReturnsAValidMapping(t *testing.T) {
	for _, text := range []string{"foo\nbar\n", "a;b\nc;d\n", "x,y,z", "23-12-2026\n"} {
		m, err := csvimport.Detect(text)
		if err != nil {
			t.Errorf("Detect(%q): %v", text, err)
			continue
		}
		if err := m.Validate(); err != nil {
			t.Errorf("Detect(%q) = %s: %v", text, show(m), err)
		}
	}
}

func TestDetectLimits(t *testing.T) {
	if _, err := csvimport.Detect("\n ; \n"); !errors.Is(err, csvimport.ErrEmpty) {
		t.Errorf("blank file: error = %v, want ErrEmpty", err)
	}
	if _, err := csvimport.Detect(strings.Repeat("a", csvimport.MaxBytes+1)); !errors.Is(err, csvimport.ErrTooLarge) {
		t.Errorf("large file: error = %v, want ErrTooLarge", err)
	}
}

func TestBlankRecordsAreEmpty(t *testing.T) {
	m := signed()
	m.HeaderLine = 0
	for _, text := range []string{`""`, "\"\"\n\"\"\n", "\u00a0", "\f", "\ufeff\"\""} {
		if _, err := csvimport.Detect(text); !errors.Is(err, csvimport.ErrEmpty) {
			t.Errorf("Detect(%q) error = %v, want ErrEmpty", text, err)
		}
		if _, err := csvimport.Parse(text, m); !errors.Is(err, csvimport.ErrEmpty) {
			t.Errorf("Parse(%q) error = %v, want ErrEmpty", text, err)
		}
	}
}

func TestDetectStrayQuoteInThePreamble(t *testing.T) {
	got, err := csvimport.Detect("Conta;\"A ordem\" principal\n" + semicolonFile)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	want := csvimport.Mapping{
		Delimiter: ";", HeaderLine: 8, Date: 0, DateFormat: csvimport.DMY,
		Description: 1, DecimalSep: ",", Amount: ptr(2),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Detect = %s, want %s", show(got), show(want))
	}
	if rows := parse(t, "Conta;\"A ordem\" principal\n"+semicolonFile, got).Rows; len(rows) != 2 || rows[0].Line != 9 {
		t.Errorf("rows = %+v", rows)
	}
}

func TestTooManyColumns(t *testing.T) {
	file := func(columns int) string {
		return "Data;Descritivo;Valor\n23-12-2026;a;1,00" + strings.Repeat(";", columns-3)
	}
	if _, err := csvimport.Detect(file(100)); err != nil {
		t.Errorf("Detect with 100 columns: %v", err)
	}
	parse(t, file(100), signed())
	_, err := csvimport.Detect(file(101))
	wantField(t, err, "content")
	_, err = csvimport.Parse(file(101), signed())
	wantField(t, err, "content")
}

func TestDetectDateOrderIgnoresInvalidYearFirstValues(t *testing.T) {
	got, err := csvimport.Detect("date;details;amount\n1234-56-78;a;1,00\n12/25/2026;b;1,00\n")
	if err != nil || got.DateFormat != csvimport.MDY {
		t.Errorf("date format = %q, %v; want mdy", got.DateFormat, err)
	}
}

func show(m csvimport.Mapping) string {
	b, err := json.Marshal(m)
	if err != nil {
		return err.Error()
	}
	return string(b)
}
