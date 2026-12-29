package csvimport_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/csvimport"
)

func TestTakeSide(t *testing.T) {
	header := strings.Join(csvimport.ExportHeader, ";") + "\n"
	const (
		out     = "2026-12-07;transfer;-20,00;X;Y;;;;\n"
		in      = "2026-12-07;transfer;20,00;X;Y;;;;\n"
		back    = "2026-12-06;transfer;-5,00;Y;X;;;;\n"
		other   = "2026-12-05;expense;-1,00;Z;;;;;\n"
		escaped = "2026-12-05;transfer;-4,00;'=X;'-Y\n"
	)
	const refused = 0
	for name, tc := range map[string]struct {
		text, source string
		want         []int64
	}{
		"named receiver":               {header + out + back + other, "Y", []int64{2000, -500, refused}},
		"signs of neither side":        {header + out + back, "Copy", []int64{-2000, 500}},
		"signs of the receiver":        {header + in + back, "Copy", []int64{2000, -500}},
		"no common source":             {header + out + other, "Copy", []int64{refused, refused}},
		"escaped names":                {header + escaped, "-Y", []int64{400}},
		"a bad row names no source":    {header + out + "x;expense;-1,00;Z;;;;;\n", "Copy", []int64{-2000, refused}},
		"another header is left alone": {strings.Replace(header, "note", "notes", 1) + out + other, "Y", []int64{-2000, -100}},
	} {
		m := signed()
		m.DateFormat, m.Amount = csvimport.YMD, ptr(2)
		table := parse(t, tc.text, m)
		table.TakeSide(tc.source)
		var got []int64
		for _, r := range table.Rows {
			got = append(got, r.Cents)
			if (r.Err != "") != (r.Cents == refused) {
				t.Errorf("%s: row = %+v", name, r)
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: cents = %v, want %v", name, got, tc.want)
		}
	}
}
