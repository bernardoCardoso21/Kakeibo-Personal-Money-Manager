package budget_test

import (
	"errors"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestParseMonth(t *testing.T) {
	tests := []struct {
		in      string
		want    budget.Month
		wantErr bool
	}{
		{"2026-01", budget.Month{Year: 2026, Month: time.January}, false},
		{"2026-12", budget.Month{Year: 2026, Month: time.December}, false},
		{"2024-02", budget.Month{Year: 2024, Month: time.February}, false},
		{"0001-01", budget.Month{Year: 1, Month: time.January}, false},
		{"9999-12", budget.Month{Year: 9999, Month: time.December}, false},
		{"0000-12", budget.Month{}, true},
		{"2026-13", budget.Month{}, true},
		{"2026-00", budget.Month{}, true},
		{"2026-1", budget.Month{}, true},
		{"26-01", budget.Month{}, true},
		{"2026-01-01", budget.Month{}, true},
		{"", budget.Month{}, true},
		{"abcd-ef", budget.Month{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := budget.ParseMonth(tt.in)
			if tt.wantErr {
				if !errors.Is(err, budget.ErrInvalidMonth) {
					t.Fatalf("err = %v, want ErrInvalidMonth", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestMonthOf(t *testing.T) {
	tests := []struct {
		name string
		in   time.Time
		want budget.Month
	}{
		{"first day", date(2026, 12, 1), budget.Month{Year: 2026, Month: time.December}},
		{"last day", date(2026, 12, 31), budget.Month{Year: 2026, Month: time.December}},
		{"leap day", date(2024, 2, 29), budget.Month{Year: 2024, Month: time.February}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := budget.MonthOf(tt.in); got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestMonthString(t *testing.T) {
	tests := []struct {
		m    budget.Month
		want string
	}{
		{budget.Month{Year: 2026, Month: time.January}, "2026-01"},
		{budget.Month{Year: 2026, Month: time.December}, "2026-12"},
		{budget.Month{Year: 2024, Month: time.September}, "2024-09"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.m.String(); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMonthFirstLastDays(t *testing.T) {
	tests := []struct {
		name  string
		m     budget.Month
		first time.Time
		last  time.Time
		days  int
	}{
		{"jan 31", budget.Month{Year: 2026, Month: time.January}, date(2026, 1, 1), date(2026, 1, 31), 31},
		{"feb 28", budget.Month{Year: 2026, Month: time.February}, date(2026, 2, 1), date(2026, 2, 28), 28},
		{"feb leap 29", budget.Month{Year: 2024, Month: time.February}, date(2024, 2, 1), date(2024, 2, 29), 29},
		{"feb 1900 non-leap", budget.Month{Year: 1900, Month: time.February}, date(1900, 2, 1), date(1900, 2, 28), 28},
		{"feb 2000 leap", budget.Month{Year: 2000, Month: time.February}, date(2000, 2, 1), date(2000, 2, 29), 29},
		{"apr 30", budget.Month{Year: 2026, Month: time.April}, date(2026, 4, 1), date(2026, 4, 30), 30},
		{"dec 31", budget.Month{Year: 2026, Month: time.December}, date(2026, 12, 1), date(2026, 12, 31), 31},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.m.First(); !got.Equal(tt.first) {
				t.Errorf("First = %v, want %v", got, tt.first)
			}
			if got := tt.m.Last(); !got.Equal(tt.last) {
				t.Errorf("Last = %v, want %v", got, tt.last)
			}
			if got := tt.m.Days(); got != tt.days {
				t.Errorf("Days = %d, want %d", got, tt.days)
			}
		})
	}
}

func TestMonthPrevNext(t *testing.T) {
	tests := []struct {
		name string
		m    budget.Month
		prev budget.Month
		next budget.Month
	}{
		{"mid year", budget.Month{Year: 2026, Month: time.June}, budget.Month{Year: 2026, Month: time.May}, budget.Month{Year: 2026, Month: time.July}},
		{"january", budget.Month{Year: 2026, Month: time.January}, budget.Month{Year: 2025, Month: time.December}, budget.Month{Year: 2026, Month: time.February}},
		{"december", budget.Month{Year: 2026, Month: time.December}, budget.Month{Year: 2026, Month: time.November}, budget.Month{Year: 2027, Month: time.January}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.m.Prev(); got != tt.prev {
				t.Errorf("Prev = %+v, want %+v", got, tt.prev)
			}
			if got := tt.m.Next(); got != tt.next {
				t.Errorf("Next = %+v, want %+v", got, tt.next)
			}
		})
	}
}

func TestMonthBefore(t *testing.T) {
	m := func(y int, mo time.Month) budget.Month { return budget.Month{Year: y, Month: mo} }
	tests := []struct {
		name string
		a, b budget.Month
		want bool
	}{
		{"earlier month same year", m(2026, 1), m(2026, 2), true},
		{"later month same year", m(2026, 2), m(2026, 1), false},
		{"equal", m(2026, 5), m(2026, 5), false},
		{"earlier year later month", m(2025, 12), m(2026, 1), true},
		{"later year earlier month", m(2026, 1), m(2025, 12), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.Before(tt.b); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseWeek(t *testing.T) {
	tests := []struct {
		in      string
		want    budget.Week
		wantErr bool
	}{
		{"2026-W01", budget.Week{Year: 2026, Week: 1}, false},
		{"2026-W05", budget.Week{Year: 2026, Week: 5}, false},
		{"2026-W52", budget.Week{Year: 2026, Week: 52}, false},
		{"0001-W01", budget.Week{Year: 1, Week: 1}, false},
		{"9999-W51", budget.Week{Year: 9999, Week: 51}, false},
		{"9999-W52", budget.Week{}, true},
		{"0000-W52", budget.Week{}, true},
		{"2026-W53", budget.Week{Year: 2026, Week: 53}, false},
		{"2020-W53", budget.Week{Year: 2020, Week: 53}, false},
		{"2025-W52", budget.Week{Year: 2025, Week: 52}, false},
		{"2025-W53", budget.Week{}, true},
		{"2024-W53", budget.Week{}, true},
		{"2026-W54", budget.Week{}, true},
		{"2026-W00", budget.Week{}, true},
		{"2026-W1", budget.Week{}, true},
		{"2026W01", budget.Week{}, true},
		{"2026-01", budget.Week{}, true},
		{"26-W01", budget.Week{}, true},
		{"2026-w01", budget.Week{}, true},
		{"", budget.Week{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := budget.ParseWeek(tt.in)
			if tt.wantErr {
				if !errors.Is(err, budget.ErrInvalidWeek) {
					t.Fatalf("err = %v, want ErrInvalidWeek", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestWeekOf(t *testing.T) {
	tests := []struct {
		name string
		in   time.Time
		want budget.Week
	}{
		{"mid year monday", date(2026, 6, 1), budget.Week{Year: 2026, Week: 23}},
		{"sunday same week", date(2026, 6, 7), budget.Week{Year: 2026, Week: 23}},
		{"jan 1 2027 belongs to 2026 W53", date(2027, 1, 1), budget.Week{Year: 2026, Week: 53}},
		{"dec 28 2026 starts W53", date(2026, 12, 28), budget.Week{Year: 2026, Week: 53}},
		{"jan 3 2027 ends W53", date(2027, 1, 3), budget.Week{Year: 2026, Week: 53}},
		{"jan 4 2027 is 2027 W01", date(2027, 1, 4), budget.Week{Year: 2027, Week: 1}},
		{"dec 30 2024 is 2025 W01", date(2024, 12, 30), budget.Week{Year: 2025, Week: 1}},
		{"jan 1 2026 is 2026 W01", date(2026, 1, 1), budget.Week{Year: 2026, Week: 1}},
		{"jan 1 2021 is 2020 W53", date(2021, 1, 1), budget.Week{Year: 2020, Week: 53}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := budget.WeekOf(tt.in); got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestWeekString(t *testing.T) {
	tests := []struct {
		w    budget.Week
		want string
	}{
		{budget.Week{Year: 2026, Week: 5}, "2026-W05"},
		{budget.Week{Year: 2026, Week: 1}, "2026-W01"},
		{budget.Week{Year: 2026, Week: 53}, "2026-W53"},
		{budget.Week{Year: 2025, Week: 22}, "2025-W22"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.w.String(); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWeekStartEnd(t *testing.T) {
	tests := []struct {
		name  string
		w     budget.Week
		start time.Time
		end   time.Time
	}{
		{"2026-W01", budget.Week{Year: 2026, Week: 1}, date(2025, 12, 29), date(2026, 1, 4)},
		{"2026-W23", budget.Week{Year: 2026, Week: 23}, date(2026, 6, 1), date(2026, 6, 7)},
		{"2026-W53", budget.Week{Year: 2026, Week: 53}, date(2026, 12, 28), date(2027, 1, 3)},
		{"2025-W01", budget.Week{Year: 2025, Week: 1}, date(2024, 12, 30), date(2025, 1, 5)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.w.Start(); !got.Equal(tt.start) {
				t.Errorf("Start = %v, want %v", got, tt.start)
			}
			if got := tt.w.End(); !got.Equal(tt.end) {
				t.Errorf("End = %v, want %v", got, tt.end)
			}
		})
	}
}

func TestWeekParseRoundTrip(t *testing.T) {
	for _, s := range []string{"2026-W05", "2026-W53", "2025-W01"} {
		w, err := budget.ParseWeek(s)
		if err != nil {
			t.Fatalf("ParseWeek(%q): %v", s, err)
		}
		if got := w.String(); got != s {
			t.Errorf("round trip %q -> %q", s, got)
		}
	}
}

func TestMonthParseRoundTrip(t *testing.T) {
	m, err := budget.ParseMonth("2026-03")
	if err != nil {
		t.Fatal(err)
	}
	if got := m.String(); got != "2026-03" {
		t.Errorf("got %q", got)
	}
}
