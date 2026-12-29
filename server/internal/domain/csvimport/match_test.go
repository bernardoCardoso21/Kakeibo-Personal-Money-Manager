package csvimport_test

import (
	"encoding/hex"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/csvimport"
)

func day(d int) time.Time { return time.Date(2026, time.March, d, 0, 0, 0, 0, time.UTC) }

func row(d int, cents int64, description string) csvimport.Row {
	return csvimport.Row{Date: day(d), Cents: cents, Description: description}
}

func TestKeys(t *testing.T) {
	source := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	coffee := row(10, -150, "Coffee")
	keys := func(rows ...csvimport.Row) []string { return csvimport.Keys(source, rows) }
	base := keys(coffee)[0]

	if raw, err := hex.DecodeString(base); err != nil || len(raw) != 32 || hex.EncodeToString(raw) != base {
		t.Fatalf("key %q is not a lower-case hex SHA-256", base)
	}

	// Stored keys must keep matching, so the hashed format cannot change.
	if want := "d7048d9057dd9635eff7523fb43fa9dac775a54a4c99ab4564557f7327036475"; base != want {
		t.Errorf("key %q, want %q", base, want)
	}

	file := []csvimport.Row{coffee, row(11, -900, "Lunch"), coffee}
	first := keys(file...)
	if again := keys(file...); !slices.Equal(first, again) {
		t.Errorf("the same file gave %v then %v", first, again)
	}

	two := keys(coffee, coffee)
	if two[0] == two[1] {
		t.Error("identical rows got the same key")
	}
	if three := keys(coffee, row(11, -900, "Lunch"), coffee, coffee); three[0] != two[0] || three[2] != two[1] || three[3] == two[0] || three[3] == two[1] {
		t.Errorf("overlapping file: got %v, first two were %v", three, two)
	}

	if other := csvimport.Keys(uuid.MustParse("22222222-2222-2222-2222-222222222222"), []csvimport.Row{coffee}); other[0] == base {
		t.Error("another source gave the same key")
	}
	for name, changed := range map[string]csvimport.Row{
		"date":        row(11, -150, "Coffee"),
		"amount":      row(10, -151, "Coffee"),
		"sign":        row(10, 150, "Coffee"),
		"description": row(10, -150, "Coffee 2"),
	} {
		if keys(changed)[0] == base {
			t.Errorf("another %s gave the same key", name)
		}
	}
	if keys(row(10, -150, "COFFEE"))[0] != base {
		t.Error("descriptions differing only in case gave different keys")
	}

	failed := coffee
	failed.Err = "invalid amount"
	if got, want := keys(failed, coffee, failed, coffee), []string{"", two[0], "", two[1]}; !slices.Equal(got, want) {
		t.Errorf("with error rows: got %v, want %v", got, want)
	}
}

func TestMatchDuplicates(t *testing.T) {
	a := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	b := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	existing := func(id uuid.UUID, d int, cents int64) csvimport.Existing {
		return csvimport.Existing{ID: id, Date: day(d), Cents: cents}
	}
	rows := func(r ...csvimport.Row) []csvimport.Row { return r }
	failed := row(10, -150, "Coffee")
	failed.Err = "invalid amount"
	coffee := row(10, -150, "Coffee")

	tests := []struct {
		name     string
		rows     []csvimport.Row
		skip     func(int) bool
		existing []csvimport.Existing
		want     map[int]uuid.UUID
	}{
		{"3 days later", rows(coffee), nil, []csvimport.Existing{existing(a, 13, -150)}, map[int]uuid.UUID{0: a}},
		{"3 days earlier", rows(coffee), nil, []csvimport.Existing{existing(a, 7, -150)}, map[int]uuid.UUID{0: a}},
		{"4 days later", rows(coffee), nil, []csvimport.Existing{existing(a, 14, -150)}, nil},
		{"4 days earlier", rows(coffee), nil, []csvimport.Existing{existing(a, 6, -150)}, nil},
		{"another amount", rows(coffee), nil, []csvimport.Existing{existing(a, 10, -151)}, nil},
		{"opposite sign", rows(coffee), nil, []csvimport.Existing{existing(a, 10, 150)}, nil},
		{"one existing for two rows", rows(coffee, coffee), nil, []csvimport.Existing{existing(a, 10, -150)}, map[int]uuid.UUID{0: a}},
		{"each existing used once", rows(coffee, coffee), nil, []csvimport.Existing{existing(a, 10, -150), existing(b, 11, -150)}, map[int]uuid.UUID{0: a, 1: b}},
		{"nearest date", rows(coffee), nil, []csvimport.Existing{existing(a, 12, -150), existing(b, 9, -150)}, map[int]uuid.UUID{0: b}},
		{"equally near takes the first", rows(coffee), nil, []csvimport.Existing{existing(b, 11, -150), existing(a, 9, -150)}, map[int]uuid.UUID{0: b}},
		{"an exact date beats an earlier row", rows(coffee, row(11, -150, "Coffee"), row(12, -150, "Coffee"), row(13, -150, "Coffee")), nil, []csvimport.Existing{existing(a, 13, -150)}, map[int]uuid.UUID{3: a}},
		{"a nearer later row beats an earlier one", rows(row(12, -150, "Coffee"), row(11, -150, "Coffee")), nil, []csvimport.Existing{existing(a, 10, -150)}, map[int]uuid.UUID{1: a}},
		{"equally near rows match in file order", rows(row(11, -150, "Coffee"), row(9, -150, "Coffee")), nil, []csvimport.Existing{existing(a, 10, -150)}, map[int]uuid.UUID{0: a}},
		{"skipped row", rows(coffee, coffee), func(i int) bool { return i == 0 }, []csvimport.Existing{existing(a, 10, -150)}, map[int]uuid.UUID{1: a}},
		{"error row", rows(failed, coffee), nil, []csvimport.Existing{existing(a, 10, -150)}, map[int]uuid.UUID{1: a}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := csvimport.MatchDuplicates(tc.rows, tc.skip, tc.existing); !maps.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
