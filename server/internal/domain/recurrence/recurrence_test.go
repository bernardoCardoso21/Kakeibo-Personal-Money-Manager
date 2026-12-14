package recurrence_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/recurrence"
)

const layout = "2006-01-02"

func d(s string) time.Time {
	t, err := time.Parse(layout, s)
	if err != nil {
		panic(err)
	}
	return t
}

func dp(s string) *time.Time {
	t := d(s)
	return &t
}

func strs(ts []time.Time) []string {
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, t.Format(layout))
	}
	return out
}

func TestValidate(t *testing.T) {
	base := func(mod func(*recurrence.Rule)) recurrence.Rule {
		r := recurrence.Rule{Frequency: recurrence.Monthly, Interval: 1, Start: d("2026-01-10")}
		mod(&r)
		return r
	}
	tests := []struct {
		name string
		rule recurrence.Rule
		want error
	}{
		{"valid monthly", base(func(r *recurrence.Rule) {}), nil},
		{"valid monthly with day", base(func(r *recurrence.Rule) { r.DayOfMonth = 31 }), nil},
		{"valid daily", base(func(r *recurrence.Rule) { r.Frequency = recurrence.Daily }), nil},
		{"valid weekly with weekday", base(func(r *recurrence.Rule) { r.Frequency = recurrence.Weekly; r.Weekday = 7 }), nil},
		{"valid yearly with day", base(func(r *recurrence.Rule) { r.Frequency = recurrence.Yearly; r.DayOfMonth = 1 }), nil},
		{"end equals start", base(func(r *recurrence.Rule) { r.End = dp("2026-01-10") }), nil},
		{"end after start", base(func(r *recurrence.Rule) { r.End = dp("2027-01-10") }), nil},
		{"interval zero", base(func(r *recurrence.Rule) { r.Interval = 0 }), recurrence.ErrInvalidInterval},
		{"interval negative", base(func(r *recurrence.Rule) { r.Interval = -2 }), recurrence.ErrInvalidInterval},
		{"interval at the maximum", base(func(r *recurrence.Rule) { r.Interval = recurrence.MaxInterval }), nil},
		{"interval above the maximum", base(func(r *recurrence.Rule) { r.Interval = recurrence.MaxInterval + 1 }), recurrence.ErrInvalidInterval},
		{"interval that overflows int32", base(func(r *recurrence.Rule) { r.Interval = 1<<32 + 1 }), recurrence.ErrInvalidInterval},
		{"unknown frequency", base(func(r *recurrence.Rule) { r.Frequency = "fortnightly" }), recurrence.ErrInvalidFrequency},
		{"empty frequency", base(func(r *recurrence.Rule) { r.Frequency = "" }), recurrence.ErrInvalidFrequency},
		{"day of month 32", base(func(r *recurrence.Rule) { r.DayOfMonth = 32 }), recurrence.ErrInvalidDay},
		{"day of month negative", base(func(r *recurrence.Rule) { r.DayOfMonth = -1 }), recurrence.ErrInvalidDay},
		{"yearly day of month 32", base(func(r *recurrence.Rule) { r.Frequency = recurrence.Yearly; r.DayOfMonth = 32 }), recurrence.ErrInvalidDay},
		{"day of month on daily", base(func(r *recurrence.Rule) { r.Frequency = recurrence.Daily; r.DayOfMonth = 5 }), recurrence.ErrInvalidDay},
		{"day of month on weekly", base(func(r *recurrence.Rule) { r.Frequency = recurrence.Weekly; r.DayOfMonth = 5 }), recurrence.ErrInvalidDay},
		{"weekday 8", base(func(r *recurrence.Rule) { r.Frequency = recurrence.Weekly; r.Weekday = 8 }), recurrence.ErrInvalidWeekday},
		{"weekday negative", base(func(r *recurrence.Rule) { r.Frequency = recurrence.Weekly; r.Weekday = -1 }), recurrence.ErrInvalidWeekday},
		{"weekday on daily", base(func(r *recurrence.Rule) { r.Frequency = recurrence.Daily; r.Weekday = 1 }), recurrence.ErrInvalidWeekday},
		{"weekday on monthly", base(func(r *recurrence.Rule) { r.Weekday = 1 }), recurrence.ErrInvalidWeekday},
		{"weekday on yearly", base(func(r *recurrence.Rule) { r.Frequency = recurrence.Yearly; r.Weekday = 1 }), recurrence.ErrInvalidWeekday},
		{"end before start", base(func(r *recurrence.Rule) { r.End = dp("2026-01-09") }), recurrence.ErrEndBeforeStart},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.rule.Validate()
			if tc.want == nil {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestNextOccurrence(t *testing.T) {
	monthly := func(interval, day int, start string) recurrence.Rule {
		return recurrence.Rule{Frequency: recurrence.Monthly, Interval: interval, DayOfMonth: day, Start: d(start)}
	}
	weekly := func(interval, wd int, start string) recurrence.Rule {
		return recurrence.Rule{Frequency: recurrence.Weekly, Interval: interval, Weekday: wd, Start: d(start)}
	}
	daily := func(interval int, start string) recurrence.Rule {
		return recurrence.Rule{Frequency: recurrence.Daily, Interval: interval, Start: d(start)}
	}
	yearly := func(interval, day int, start string) recurrence.Rule {
		return recurrence.Rule{Frequency: recurrence.Yearly, Interval: interval, DayOfMonth: day, Start: d(start)}
	}
	withEnd := func(r recurrence.Rule, end string) recurrence.Rule { r.End = dp(end); return r }
	paused := func(r recurrence.Rule) recurrence.Rule { r.Paused = true; return r }

	tests := []struct {
		name   string
		rule   recurrence.Rule
		after  string
		want   string
		wantOK bool
	}{
		{"daily next day", daily(1, "2026-01-01"), "2026-01-05", "2026-01-06", true},
		{"daily across month end", daily(1, "2026-01-01"), "2026-01-31", "2026-02-01", true},
		{"daily across year end", daily(1, "2026-01-01"), "2026-12-31", "2027-01-01", true},
		{"daily leap day", daily(1, "2028-01-01"), "2028-02-28", "2028-02-29", true},
		{"daily after leap day", daily(1, "2028-01-01"), "2028-02-29", "2028-03-01", true},
		{"daily interval 3", daily(3, "2026-01-01"), "2026-01-01", "2026-01-04", true},
		{"daily interval 3 between occurrences", daily(3, "2026-01-01"), "2026-01-02", "2026-01-04", true},
		{"daily interval 3 across month end", daily(3, "2026-01-01"), "2026-01-31", "2026-02-03", true},
		{"daily interval 3 across year end", daily(3, "2026-01-01"), "2026-12-30", "2027-01-02", true},

		{"weekly default weekday from start", weekly(1, 0, "2026-12-16"), "2026-12-16", "2026-12-23", true},
		{"weekly explicit weekday after start", weekly(2, 1, "2026-12-16"), "2026-12-01", "2026-12-21", true},
		{"weekly interval 2 second", weekly(2, 1, "2026-12-16"), "2026-12-21", "2027-01-04", true},
		{"weekly interval 2 third", weekly(2, 1, "2026-12-16"), "2027-01-04", "2027-01-18", true},
		{"weekly sunday across year", weekly(1, 7, "2026-12-27"), "2026-12-27", "2027-01-03", true},
		{"weekly interval 3 across year", weekly(3, 3, "2026-12-09"), "2026-12-09", "2026-12-30", true},
		{"weekly interval 3 across year second", weekly(3, 3, "2026-12-09"), "2026-12-30", "2027-01-20", true},

		{"monthly default day from start", monthly(1, 0, "2026-01-20"), "2026-01-20", "2026-02-20", true},
		{"monthly day 15 before start day", monthly(1, 15, "2026-12-10"), "2026-12-01", "2026-12-15", true},
		{"monthly day 15 second", monthly(1, 15, "2026-12-10"), "2026-12-15", "2027-01-15", true},
		{"monthly interval 2 first", monthly(2, 15, "2026-12-20"), "2026-12-20", "2027-01-15", true},
		{"monthly interval 2 second", monthly(2, 15, "2026-12-20"), "2027-01-15", "2027-03-15", true},
		{"monthly interval 2 third", monthly(2, 15, "2026-12-20"), "2027-03-15", "2027-05-15", true},
		{"monthly interval 2 skipped month", monthly(2, 15, "2026-12-20"), "2027-02-01", "2027-03-15", true},
		{"monthly day 31 jan to feb", monthly(1, 31, "2027-01-31"), "2027-01-31", "2027-02-28", true},
		{"monthly day 31 clamp does not stick", monthly(1, 31, "2027-01-31"), "2027-02-28", "2027-03-31", true},
		{"monthly day 31 to april", monthly(1, 31, "2027-01-31"), "2027-03-31", "2027-04-30", true},
		{"monthly day 31 leap feb", monthly(1, 31, "2028-01-31"), "2028-01-31", "2028-02-29", true},
		{"monthly day 30 feb", monthly(1, 30, "2027-01-30"), "2027-01-30", "2027-02-28", true},
		{"monthly day 29 feb non-leap", monthly(1, 29, "2027-01-29"), "2027-01-29", "2027-02-28", true},
		{"monthly day 29 feb leap", monthly(1, 29, "2028-01-29"), "2028-01-29", "2028-02-29", true},
		{"monthly clamped first occurrence", monthly(1, 31, "2027-02-10"), "2027-01-01", "2027-02-28", true},
		{"monthly across year", monthly(1, 15, "2026-01-01"), "2026-12-15", "2027-01-15", true},

		{"yearly leap day to non-leap", yearly(1, 0, "2024-02-29"), "2024-02-29", "2025-02-28", true},
		{"yearly clamp does not stick 2026", yearly(1, 0, "2024-02-29"), "2025-02-28", "2026-02-28", true},
		{"yearly clamp does not stick 2027", yearly(1, 0, "2024-02-29"), "2026-02-28", "2027-02-28", true},
		{"yearly back to leap", yearly(1, 0, "2024-02-29"), "2027-02-28", "2028-02-29", true},
		{"yearly interval 2", yearly(2, 0, "2026-06-15"), "2026-06-15", "2028-06-15", true},
		{"yearly explicit day", yearly(1, 20, "2026-06-15"), "2026-01-01", "2026-06-20", true},
		{"yearly explicit day before start day goes next year", yearly(1, 10, "2026-06-15"), "2026-01-01", "2027-06-10", true},

		{"after before start returns first", monthly(1, 15, "2026-12-10"), "2020-01-01", "2026-12-15", true},
		{"after before start day anchor equals start", daily(1, "2026-12-10"), "2026-12-01", "2026-12-10", true},
		{"strictly after an occurrence", monthly(1, 15, "2026-01-01"), "2026-03-15", "2026-04-15", true},
		{"after between occurrences", monthly(1, 15, "2026-01-01"), "2026-03-16", "2026-04-15", true},

		{"end inclusive", withEnd(monthly(1, 15, "2026-01-01"), "2026-03-15"), "2026-02-15", "2026-03-15", true},
		{"past end", withEnd(monthly(1, 15, "2026-01-01"), "2026-03-15"), "2026-03-15", "", false},
		{"far past end", withEnd(monthly(1, 15, "2026-01-01"), "2026-03-15"), "2030-01-01", "", false},
		{"end before next occurrence", withEnd(monthly(1, 15, "2026-01-01"), "2026-03-14"), "2026-02-15", "", false},
		{"daily end same as start", withEnd(daily(1, "2026-01-01"), "2026-01-01"), "2025-12-31", "2026-01-01", true},
		{"paused", paused(monthly(1, 15, "2026-01-01")), "2026-01-01", "", false},
		{"paused before start", paused(daily(1, "2026-01-01")), "2020-01-01", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := recurrence.NextOccurrence(tc.rule, d(tc.after))
			if ok != tc.wantOK {
				t.Fatalf("NextOccurrence ok = %v, want %v (got %s)", ok, tc.wantOK, got.Format(layout))
			}
			if !ok {
				return
			}
			if !got.Equal(d(tc.want)) {
				t.Fatalf("NextOccurrence = %s, want %s", got.Format(layout), tc.want)
			}
		})
	}
}

func TestOccurrencesBetween(t *testing.T) {
	monthly := func(interval, day int, start string) recurrence.Rule {
		return recurrence.Rule{Frequency: recurrence.Monthly, Interval: interval, DayOfMonth: day, Start: d(start)}
	}
	weekly := func(interval, wd int, start string) recurrence.Rule {
		return recurrence.Rule{Frequency: recurrence.Weekly, Interval: interval, Weekday: wd, Start: d(start)}
	}
	daily := func(interval int, start string) recurrence.Rule {
		return recurrence.Rule{Frequency: recurrence.Daily, Interval: interval, Start: d(start)}
	}
	yearly := func(interval, day int, start string) recurrence.Rule {
		return recurrence.Rule{Frequency: recurrence.Yearly, Interval: interval, DayOfMonth: day, Start: d(start)}
	}
	withEnd := func(r recurrence.Rule, end string) recurrence.Rule { r.End = dp(end); return r }
	paused := func(r recurrence.Rule) recurrence.Rule { r.Paused = true; return r }

	tests := []struct {
		name string
		rule recurrence.Rule
		from string
		to   string
		want []string
	}{
		{
			"daily across month and leap day", daily(1, "2028-01-01"), "2028-02-27", "2028-03-02",
			[]string{"2028-02-27", "2028-02-28", "2028-02-29", "2028-03-01", "2028-03-02"},
		},
		{
			"daily across year end", daily(1, "2026-01-01"), "2026-12-30", "2027-01-02",
			[]string{"2026-12-30", "2026-12-31", "2027-01-01", "2027-01-02"},
		},
		{
			"daily interval 3", daily(3, "2026-01-01"), "2026-01-01", "2026-01-13",
			[]string{"2026-01-01", "2026-01-04", "2026-01-07", "2026-01-10", "2026-01-13"},
		},
		{
			"daily interval 3 across month", daily(3, "2026-01-01"), "2026-01-28", "2026-02-07",
			[]string{"2026-01-28", "2026-01-31", "2026-02-03", "2026-02-06"},
		},

		{
			"weekly interval 2 monday from wednesday", weekly(2, 1, "2026-12-16"), "2026-12-01", "2027-01-31",
			[]string{"2026-12-21", "2027-01-04", "2027-01-18"},
		},
		{
			"weekly sunday across year", weekly(1, 7, "2026-12-27"), "2026-12-01", "2027-01-10",
			[]string{"2026-12-27", "2027-01-03", "2027-01-10"},
		},
		{
			"weekly interval 3 across year", weekly(3, 3, "2026-12-09"), "2026-12-01", "2027-02-28",
			[]string{"2026-12-09", "2026-12-30", "2027-01-20", "2027-02-10"},
		},
		{
			"weekly default weekday", weekly(1, 0, "2026-12-16"), "2026-12-01", "2027-01-06",
			[]string{"2026-12-16", "2026-12-23", "2026-12-30", "2027-01-06"},
		},

		{
			"monthly interval 2 anchor after start", monthly(2, 15, "2026-12-20"), "2026-12-01", "2027-06-01",
			[]string{"2027-01-15", "2027-03-15", "2027-05-15"},
		},
		{
			"monthly day 15 start before anchor", monthly(1, 15, "2026-12-10"), "2026-12-01", "2027-01-31",
			[]string{"2026-12-15", "2027-01-15"},
		},
		{
			"monthly day 31 clamp does not stick", monthly(1, 31, "2027-01-31"), "2027-01-01", "2027-04-30",
			[]string{"2027-01-31", "2027-02-28", "2027-03-31", "2027-04-30"},
		},
		{
			"monthly day 31 leap year", monthly(1, 31, "2028-01-31"), "2028-01-01", "2028-03-31",
			[]string{"2028-01-31", "2028-02-29", "2028-03-31"},
		},
		{
			"monthly day 30 february", monthly(1, 30, "2027-01-30"), "2027-01-01", "2027-03-31",
			[]string{"2027-01-30", "2027-02-28", "2027-03-30"},
		},
		{
			"monthly day 29 february leap", monthly(1, 29, "2028-01-29"), "2028-01-01", "2028-03-31",
			[]string{"2028-01-29", "2028-02-29", "2028-03-29"},
		},
		{
			"monthly day 29 february non-leap", monthly(1, 29, "2027-01-29"), "2027-01-01", "2027-03-31",
			[]string{"2027-01-29", "2027-02-28", "2027-03-29"},
		},
		{
			"monthly clamped first occurrence", monthly(1, 31, "2027-02-10"), "2027-01-01", "2027-04-30",
			[]string{"2027-02-28", "2027-03-31", "2027-04-30"},
		},
		{
			"monthly default day from start", monthly(1, 0, "2026-01-20"), "2026-01-01", "2026-04-30",
			[]string{"2026-01-20", "2026-02-20", "2026-03-20", "2026-04-20"},
		},

		{
			"yearly leap day", yearly(1, 0, "2024-02-29"), "2024-01-01", "2028-12-31",
			[]string{"2024-02-29", "2025-02-28", "2026-02-28", "2027-02-28", "2028-02-29"},
		},
		{
			"yearly interval 2", yearly(2, 0, "2026-06-15"), "2026-01-01", "2031-12-31",
			[]string{"2026-06-15", "2028-06-15", "2030-06-15"},
		},

		{
			"inclusive bounds", monthly(1, 15, "2026-01-01"), "2026-02-15", "2026-04-15",
			[]string{"2026-02-15", "2026-03-15", "2026-04-15"},
		},
		{
			"single day range hit", monthly(1, 15, "2026-01-01"), "2026-03-15", "2026-03-15",
			[]string{"2026-03-15"},
		},
		{"single day range miss", monthly(1, 15, "2026-01-01"), "2026-03-16", "2026-03-16", nil},
		{"from after to", monthly(1, 15, "2026-01-01"), "2026-06-01", "2026-01-01", nil},
		{"range before start", monthly(1, 15, "2026-06-01"), "2026-01-01", "2026-05-31", nil},
		{"range ending before first occurrence", monthly(1, 15, "2026-06-01"), "2026-05-01", "2026-06-14", nil},
		{
			"range partially before start", monthly(1, 15, "2026-03-20"), "2026-01-01", "2026-06-30",
			[]string{"2026-04-15", "2026-05-15", "2026-06-15"},
		},
		{
			"range starts on start", daily(1, "2026-03-20"), "2026-03-20", "2026-03-22",
			[]string{"2026-03-20", "2026-03-21", "2026-03-22"},
		},

		{
			"end inclusive", withEnd(monthly(1, 15, "2026-01-01"), "2026-03-15"), "2026-01-01", "2026-12-31",
			[]string{"2026-01-15", "2026-02-15", "2026-03-15"},
		},
		{
			"end cuts range", withEnd(daily(1, "2026-01-01"), "2026-01-03"), "2026-01-01", "2026-01-10",
			[]string{"2026-01-01", "2026-01-02", "2026-01-03"},
		},
		{"range after end", withEnd(monthly(1, 15, "2026-01-01"), "2026-03-15"), "2026-04-01", "2026-12-31", nil},
		{"paused", paused(daily(1, "2026-01-01")), "2026-01-01", "2026-01-31", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := strs(recurrence.OccurrencesBetween(tc.rule, d(tc.from), d(tc.to)))
			want := tc.want
			if want == nil {
				want = []string{}
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("OccurrencesBetween = %v, want %v", got, want)
			}
		})
	}
}

func TestOccurrencesBetweenMonthlyDay31TwoYears(t *testing.T) {
	r := recurrence.Rule{Frequency: recurrence.Monthly, Interval: 1, DayOfMonth: 31, Start: d("2027-01-01")}
	got := recurrence.OccurrencesBetween(r, d("2027-01-01"), d("2028-12-31"))
	if len(got) != 24 {
		t.Fatalf("got %d occurrences, want 24: %v", len(got), strs(got))
	}
	month := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)
	for i, g := range got {
		last := month.AddDate(0, 1, -1).Day()
		wantDay := min(31, last)
		want := time.Date(month.Year(), month.Month(), wantDay, 0, 0, 0, 0, time.UTC)
		if !g.Equal(want) {
			t.Fatalf("occurrence %d = %s, want %s", i, g.Format(layout), want.Format(layout))
		}
		month = month.AddDate(0, 1, 0)
	}
}

func TestOccurrencesMatchChainedNextOccurrence(t *testing.T) {
	rules := []struct {
		name string
		rule recurrence.Rule
		from string
		to   string
	}{
		{"daily 1", recurrence.Rule{Frequency: recurrence.Daily, Interval: 1, Start: d("2026-01-01")}, "2026-12-20", "2027-02-10"},
		{"daily 3", recurrence.Rule{Frequency: recurrence.Daily, Interval: 3, Start: d("2026-01-01")}, "2026-12-20", "2027-02-10"},
		{"weekly 2 monday", recurrence.Rule{Frequency: recurrence.Weekly, Interval: 2, Weekday: 1, Start: d("2026-12-16")}, "2026-12-01", "2027-03-01"},
		{"weekly 3 across year", recurrence.Rule{Frequency: recurrence.Weekly, Interval: 3, Weekday: 3, Start: d("2026-12-09")}, "2026-12-01", "2027-06-01"},
		{"monthly 31", recurrence.Rule{Frequency: recurrence.Monthly, Interval: 1, DayOfMonth: 31, Start: d("2027-01-31")}, "2027-01-01", "2028-12-31"},
		{"monthly 2 day 15", recurrence.Rule{Frequency: recurrence.Monthly, Interval: 2, DayOfMonth: 15, Start: d("2026-12-20")}, "2026-12-01", "2028-01-01"},
		{"yearly leap", recurrence.Rule{Frequency: recurrence.Yearly, Interval: 1, Start: d("2024-02-29")}, "2024-01-01", "2032-12-31"},
		{"monthly with end", recurrence.Rule{Frequency: recurrence.Monthly, Interval: 1, DayOfMonth: 10, Start: d("2026-01-01"), End: dp("2026-09-10")}, "2026-01-01", "2026-12-31"},
	}
	for _, tc := range rules {
		t.Run(tc.name, func(t *testing.T) {
			from, to := d(tc.from), d(tc.to)
			got := strs(recurrence.OccurrencesBetween(tc.rule, from, to))

			chained := []string{}
			cur := from.AddDate(0, 0, -1)
			for i := 0; i < 10000; i++ {
				next, ok := recurrence.NextOccurrence(tc.rule, cur)
				if !ok || next.After(to) {
					break
				}
				chained = append(chained, next.Format(layout))
				cur = next
			}
			if len(chained) == 0 {
				t.Fatal("chained NextOccurrence produced no dates; test setup is meaningless")
			}
			if !reflect.DeepEqual(got, chained) {
				t.Fatalf("OccurrencesBetween = %v, chained NextOccurrence = %v", got, chained)
			}
		})
	}
}
