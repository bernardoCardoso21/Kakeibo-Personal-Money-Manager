package txn_test

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
)

func TestCursorRoundTrip(t *testing.T) {
	id := uuid.MustParse("7e1d2c3b-4a5f-4e6d-8c7b-1a2b3c4d5e03")
	c := txn.Cursor{Date: time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC), ID: id}
	s := c.Encode()
	if s == "" {
		t.Fatal("empty cursor")
	}
	got, err := txn.DecodeCursor(s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != id || got.Date.Format(time.DateOnly) != "2026-02-28" {
		t.Errorf("got %+v, want %+v", got, c)
	}
}

func TestCursorIsURLSafe(t *testing.T) {
	for i := range 50 {
		s := txn.Cursor{Date: time.Date(2026, 1, 1+i%28, 0, 0, 0, 0, time.UTC), ID: uuid.New()}.Encode()
		for _, r := range s {
			if r == '+' || r == '/' || r == '=' || r == '&' || r == '?' {
				t.Fatalf("cursor %q contains %q", s, r)
			}
		}
	}
}

func TestDecodeCursorRejects(t *testing.T) {
	raw := base64.RawURLEncoding.EncodeToString
	for _, s := range []string{
		"",
		"!!!",
		raw([]byte("2026-12-13")),
		raw([]byte("not-a-date|7e1d2c3b-4a5f-4e6d-8c7b-1a2b3c4d5e03")),
		raw([]byte("2026-12-13|not-a-uuid")),
		raw([]byte("2026-13-01|7e1d2c3b-4a5f-4e6d-8c7b-1a2b3c4d5e03")),
	} {
		_, err := txn.DecodeCursor(s)
		wantField(t, err, "cursor")
	}
}

func TestFilterValidate(t *testing.T) {
	d := func(s string) *time.Time {
		v, _ := time.Parse(time.DateOnly, s)
		return &v
	}
	tests := []struct {
		name  string
		f     txn.Filter
		field string
	}{
		{"empty", txn.Filter{}, ""},
		{"one day", txn.Filter{From: d("2026-12-01"), To: d("2026-12-01")}, ""},
		{"equal amounts", txn.Filter{MinCents: ptr[int64](100), MaxCents: ptr[int64](100)}, ""},
		{"open ranges", txn.Filter{From: d("2026-12-01"), MaxCents: ptr[int64](5)}, ""},
		{"from after to", txn.Filter{From: d("2026-12-02"), To: d("2026-12-01")}, "from"},
		{"min above max", txn.Filter{MinCents: ptr[int64](101), MaxCents: ptr[int64](100)}, "minCents"},
		{"negative min", txn.Filter{MinCents: ptr[int64](-1)}, "minCents"},
		{"negative max", txn.Filter{MaxCents: ptr[int64](-1)}, "maxCents"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.f.Validate()
			if tt.field == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			wantField(t, err, tt.field)
		})
	}
}
