package demo_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/demo"
)

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

var today = day(2026, time.December, 16)

func TestGenerateIsDeterministic(t *testing.T) {
	a := demo.Generate(1, today)
	b := demo.Generate(1, today)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed and date produced different data")
	}
	if reflect.DeepEqual(a, demo.Generate(2, today)) {
		t.Fatal("different seeds produced identical data")
	}
}

func TestGenerateHasTheSpecifiedShape(t *testing.T) {
	d := demo.Generate(1, today)
	var names []string
	for _, s := range d.Sources {
		names = append(names, s.Name)
	}
	want := []string{"Main Bank", "Savings Bank", "Card Marketplace", "Coaching Platform"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("sources = %v, want %v", names, want)
	}
	if len(d.Goals) != 2 {
		t.Fatalf("goals = %d, want 2", len(d.Goals))
	}
	expense := map[string]bool{}
	extra, transfers := 0, 0
	for _, tx := range d.Transactions {
		switch {
		case tx.Type == "expense":
			expense[tx.Category] = true
		case tx.Type == "income" && tx.IncomeKind == "extra":
			extra++
		case tx.Type == "transfer":
			transfers++
		}
	}
	for _, c := range []string{"Food", "TCGs", "Trips", "Subscriptions", "Health", "Utilities"} {
		if !expense[c] {
			t.Errorf("no expense in category %q", c)
		}
	}
	if extra < 2 {
		t.Errorf("extra incomes = %d, want at least 2", extra)
	}
	if transfers < 1 {
		t.Error("no transfers")
	}
}

func TestGenerateSalaryRuleIsMonthlyOnThe25th(t *testing.T) {
	d := demo.Generate(1, today)
	for _, r := range d.Rules {
		if r.Type == "income" && r.IncomeKind == "regular" && r.Frequency == "monthly" && r.DayOfMonth == 25 && r.Category == "Salary" {
			if want := day(2026, time.December, 25); !r.NextRunDate.Equal(want) {
				t.Fatalf("salary NextRunDate = %v, want %v", r.NextRunDate, want)
			}
			return
		}
	}
	t.Fatal("no monthly salary rule on the 25th")
}

func TestGenerateHistoryEndsTodayAndSpansSixMonths(t *testing.T) {
	for _, now := range []time.Time{today, day(2027, time.March, 1), day(2028, time.February, 29)} {
		d := demo.Generate(1, now)
		if len(d.Transactions) == 0 {
			t.Fatalf("today=%v: no transactions", now)
		}
		first, last := d.Transactions[0].Date, d.Transactions[0].Date
		for _, tx := range d.Transactions {
			if tx.Date.Before(first) {
				first = tx.Date
			}
			if tx.Date.After(last) {
				last = tx.Date
			}
		}
		if !last.Equal(now) {
			t.Errorf("today=%v: last transaction %v, want today", now, last)
		}
		if first.After(now.AddDate(0, -5, 0)) {
			t.Errorf("today=%v: first transaction %v, want at least 5 months of history", now, first)
		}
		for _, g := range d.Goals {
			for _, c := range g.Contributions {
				if c.Date.After(now) {
					t.Errorf("goal contribution %v is after today", c.Date)
				}
			}
		}
	}
}

func TestGenerateIsInternallyConsistent(t *testing.T) {
	d := demo.Generate(1, today)
	sources := map[string]bool{}
	balance := map[string]int64{}
	for _, s := range d.Sources {
		sources[s.Key] = true
		balance[s.Key] = s.OpeningCents
	}
	rules := map[string]demo.Rule{}
	for _, r := range d.Rules {
		rules[r.Key] = r
		if !sources[r.Source] {
			t.Errorf("rule %s: unknown source %q", r.Key, r.Source)
		}
		if !r.NextRunDate.After(today) {
			t.Errorf("rule %s: NextRunDate %v is not after today", r.Key, r.NextRunDate)
		}
	}
	seen := map[string]bool{}
	for i, tx := range d.Transactions {
		if tx.AmountCents <= 0 || tx.AmountCents > 100_000_000 {
			t.Errorf("tx %d: amount %d out of range", i, tx.AmountCents)
		}
		if tx.Date.After(today) {
			t.Errorf("tx %d: dated after today", i)
		}
		if !sources[tx.Source] {
			t.Fatalf("tx %d: unknown source %q", i, tx.Source)
		}
		if (tx.Type == "transfer") != (tx.ToSource != "") || tx.ToSource == tx.Source {
			t.Errorf("tx %d: bad transfer target", i)
		}
		if (tx.Type == "income") != (tx.IncomeKind != "") || (tx.AddsToBudget && tx.IncomeKind != "extra") {
			t.Errorf("tx %d: bad income fields", i)
		}
		if (tx.Type == "expense" || tx.Type == "income") != (tx.Category != "") {
			t.Errorf("tx %d: bad category", i)
		}
		if tx.Rule != "" {
			if _, ok := rules[tx.Rule]; !ok || !tx.OccurrenceDay.Equal(tx.Date) {
				t.Errorf("tx %d: bad rule link", i)
			}
			key := tx.Rule + tx.Date.Format("2006-01-02")
			if seen[key] {
				t.Errorf("tx %d: duplicate occurrence", i)
			}
			seen[key] = true
		}
		switch tx.Type {
		case "expense":
			balance[tx.Source] -= tx.AmountCents
		case "income":
			balance[tx.Source] += tx.AmountCents
		case "transfer":
			balance[tx.Source] -= tx.AmountCents
			balance[tx.ToSource] += tx.AmountCents
		default:
			t.Errorf("tx %d: unexpected type %q", i, tx.Type)
		}
	}
	for k, b := range balance {
		if b < 0 {
			t.Errorf("source %s ends at %d", k, b)
		}
	}
}

func TestGenerateStaysUnderTheVolumeCap(t *testing.T) {
	d := demo.Generate(1, today)
	if n := len(d.Transactions); n == 0 || n > 1500 {
		t.Fatalf("transactions = %d, want 1..1500", n)
	}
	for _, g := range d.Goals {
		if len(g.Contributions) > 100 || g.TargetCents <= 0 || g.TargetCents > 100_000_000 {
			t.Errorf("goal %q out of bounds", g.Name)
		}
	}
}

func TestGenerateSetsABudgetForTheCurrentMonth(t *testing.T) {
	d := demo.Generate(1, today)
	for _, b := range d.Budgets {
		if b.Month.Equal(day(2026, time.December, 1)) && b.AmountCents > 0 {
			return
		}
	}
	t.Fatal("no budget for the current month")
}

func TestGenerateLeavesSomethingSafeToSpendEveryDay(t *testing.T) {
	for now := day(2026, time.January, 1); now.Before(day(2027, time.March, 1)); now = now.AddDate(0, 0, 1) {
		d := demo.Generate(1, now)
		month := day(now.Year(), now.Month(), 1)
		var effective, spentOther, spentToday int64
		for _, b := range d.Budgets {
			if b.Month.Equal(month) {
				effective = b.AmountCents
			}
		}
		for _, tx := range d.Transactions {
			if tx.Date.Before(month) {
				continue
			}
			switch {
			case tx.Type == "income" && tx.AddsToBudget:
				effective += tx.AmountCents
			case tx.Type == "expense" && tx.Date.Equal(now):
				spentToday += tx.AmountCents
			case tx.Type == "expense":
				spentOther += tx.AmountCents
			}
		}
		daysLeft := int64(day(now.Year(), now.Month()+1, 0).Day() - now.Day() + 1)
		if safe := (effective-spentOther)/daysLeft - spentToday; safe < 500 {
			t.Errorf("today=%s: safe to spend %d cents, want at least 500", now.Format("2006-01-02"), safe)
		}
	}
}

func TestGenerateHasNamedBudgets(t *testing.T) {
	for now, startWeek := range map[time.Time]time.Time{
		today:                       day(2026, time.June, 1),
		day(2027, time.January, 16): day(2026, time.June, 29),
	} {
		want := []demo.NamedBudget{
			{Name: "Groceries", AmountCents: 15000, Period: "weeks", IntervalWeeks: 2, StartWeek: startWeek, Categories: []string{"Food"}},
			{Name: "Hobbies", AmountCents: 150000, Period: "year", Categories: []string{"TCGs", "Trips"}},
		}
		if got := demo.Generate(1, now).NamedBudgets; !reflect.DeepEqual(got, want) {
			t.Errorf("today=%s: named budgets = %+v, want %+v", now.Format("2006-01-02"), got, want)
		}
	}
}

func TestGenerateHasTaxRates(t *testing.T) {
	want := []demo.TaxRate{
		{Category: "Cardmarket sales", RateBps: 2000, From: day(2026, time.June, 1)},
		{Category: "Metafy", RateBps: 2500, From: day(2026, time.June, 1)},
	}
	if got := demo.Generate(1, today).TaxRates; !reflect.DeepEqual(got, want) {
		t.Errorf("tax rates = %+v, want %+v", got, want)
	}
}
