package demo

import (
	"math/rand/v2"
	"sort"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
)

type Source struct {
	Key          string
	Name         string
	Kind         string
	OpeningCents int64
	Color        string
	Icon         string
}

type Transaction struct {
	Type          string
	AmountCents   int64
	Date          time.Time
	Source        string
	ToSource      string
	Category      string
	IncomeKind    string
	AddsToBudget  bool
	Note          string
	Rule          string
	OccurrenceDay time.Time
}

type Rule struct {
	Key         string
	Type        string
	AmountCents int64
	Source      string
	Category    string
	IncomeKind  string
	Note        string
	Frequency   string
	DayOfMonth  int
	StartDate   time.Time
	NextRunDate time.Time
}

type Contribution struct {
	AmountCents int64
	Date        time.Time
	Note        string
}

type Goal struct {
	Name          string
	TargetCents   int64
	Deadline      time.Time
	Color         string
	Icon          string
	Contributions []Contribution
}

type Budget struct {
	Month       time.Time
	AmountCents int64
}

type NamedBudget struct {
	Name          string
	AmountCents   int64
	Period        string
	IntervalWeeks int
	StartWeek     time.Time
	Categories    []string
}

type TaxRate struct {
	Category string
	RateBps  int
	From     time.Time
}

type Dataset struct {
	Sources      []Source
	Transactions []Transaction
	Rules        []Rule
	Goals        []Goal
	Budgets      []Budget
	NamedBudgets []NamedBudget
	TaxRates     []TaxRate
}

const (
	main        = "main"
	savings     = "savings"
	card        = "card"
	coaching    = "coaching"
	typeExp     = "expense"
	typeInc     = "income"
	kindRegular = "regular"
	kindExtra   = "extra"
)

type plannedRule struct {
	key, typ, category, note string
	cents                    int64
	day                      int
}

var plannedRules = []plannedRule{
	{"salary", typeInc, "Salary", "Monthly salary", 185000, 25},
	{"gym", typeExp, "Health", "Gym membership", 2990, 10},
	{"streaming", typeExp, "Subscriptions", "Streaming", 1299, 5},
	{"internet", typeExp, "Utilities", "Internet", 3990, 8},
	{"cloud", typeExp, "Subscriptions", "Cloud storage", 299, 12},
	{"phone", typeExp, "Utilities", "Phone plan", 1500, 15},
	{"electricity", typeExp, "Utilities", "Electricity", 6240, 20},
}

var (
	foodNotes   = []string{"Groceries", "Lunch", "Coffee", "Bakery", "Dinner out", "Market"}
	tcgNotes    = []string{"Booster box", "Singles order", "Sleeves and deck box", "Local tournament entry"}
	tripNotes   = []string{"Train tickets", "Weekend in Porto", "Hostel booking", "Day trip"}
	healthNotes = []string{"Pharmacy", "Dentist", "Physio session"}
)

// Generate returns about six months of fake history ending on today, derived only from seed and today.
func Generate(seed int64, today time.Time) Dataset {
	today = date(today.Year(), today.Month(), today.Day())
	rng := rand.New(rand.NewPCG(uint64(seed), 0x6b616b6569626f))
	between := func(lo, hi int64) int64 { return lo + rng.Int64N(hi-lo+1) }
	pick := func(xs []string) string { return xs[rng.IntN(len(xs))] }

	thisMonth := date(today.Year(), today.Month(), 1)
	firstMonth := thisMonth.AddDate(0, -6, 0)
	start := firstMonth

	d := Dataset{
		Sources: []Source{
			{main, "Main Bank", "bank", 200000, "#2563eb", "landmark"},
			{savings, "Savings Bank", "savings", 400000, "#16a34a", "piggy-bank"},
			{card, "Card Marketplace", "marketplace", 12000, "#9333ea", "store"},
			{coaching, "Coaching Platform", "platform", 6000, "#0d9488", "graduation-cap"},
		},
		Budgets: []Budget{{firstMonth, 175000}, {thisMonth, 180000}},
		NamedBudgets: []NamedBudget{
			{Name: "Groceries", AmountCents: 15000, Period: "weeks", IntervalWeeks: 2, StartWeek: budget.WeekOf(firstMonth).Start(), Categories: []string{"Food"}},
			{Name: "Hobbies", AmountCents: 150000, Period: "year", Categories: []string{"TCGs", "Trips"}},
		},
		TaxRates: []TaxRate{
			{Category: "Cardmarket sales", RateBps: 2000, From: firstMonth},
			{Category: "Metafy", RateBps: 2500, From: firstMonth},
		},
	}
	balance := map[string]int64{}
	for _, s := range d.Sources {
		balance[s.Key] = s.OpeningCents
	}

	for _, r := range plannedRules {
		d.Rules = append(d.Rules, Rule{
			Key: r.key, Type: r.typ, AmountCents: r.cents, Source: main, Category: r.category,
			IncomeKind: regularIfIncome(r.typ), Note: r.note,
			Frequency: "monthly", DayOfMonth: r.day, StartDate: start, NextRunDate: nextOccurrence(r.day, today),
		})
	}

	planned := map[time.Time][]Transaction{}
	plan := func(t Transaction) {
		if t.Date.Before(start) || t.Date.After(today) {
			return
		}
		planned[t.Date] = append(planned[t.Date], t)
	}
	for m := firstMonth; !m.After(thisMonth); m = m.AddDate(0, 1, 0) {
		dim := daysIn(m)
		at := func(day int) time.Time { return date(m.Year(), m.Month(), min(day, dim)) }
		for _, r := range plannedRules {
			plan(Transaction{
				Type: r.typ, AmountCents: r.cents, Date: at(r.day), Source: main, Category: r.category,
				IncomeKind: regularIfIncome(r.typ), Note: r.note,
				Rule: r.key, OccurrenceDay: at(r.day),
			})
		}
		for day := 1; day <= dim; day++ {
			if rng.IntN(100) < 75 {
				for i := 0; i <= rng.IntN(2); i++ {
					plan(Transaction{Type: typeExp, AmountCents: between(350, 1500), Date: at(day), Source: main, Category: "Food", Note: pick(foodNotes)})
				}
			}
		}
		for i := 0; i < 2; i++ {
			plan(Transaction{Type: typeExp, AmountCents: between(2000, 12000), Date: at(1 + rng.IntN(dim)), Source: main, Category: "TCGs", Note: pick(tcgNotes)})
		}
		plan(Transaction{Type: typeExp, AmountCents: between(500, 4500), Date: at(1 + rng.IntN(dim)), Source: main, Category: "Health", Note: pick(healthNotes)})
		if int(m.Month())%2 == 0 {
			plan(Transaction{Type: typeExp, AmountCents: between(4000, 22000), Date: at(1 + rng.IntN(dim)), Source: main, Category: "Trips", Note: pick(tripNotes)})
		}
		plan(Transaction{
			Type: typeInc, AmountCents: between(1500, 9000), Date: at(3 + rng.IntN(18)), Source: card, Category: "Cardmarket sales",
			IncomeKind: kindExtra, AddsToBudget: true, Note: "Card sale payout",
		})
		if rng.IntN(2) == 0 {
			plan(Transaction{
				Type: typeInc, AmountCents: between(3000, 12000), Date: at(10 + rng.IntN(18)), Source: coaching, Category: "Metafy",
				IncomeKind: kindExtra, AddsToBudget: rng.IntN(2) == 0, Note: "Coaching session",
			})
		}
	}

	for day := start; !day.After(today); day = day.AddDate(0, 0, 1) {
		foodToday := false
		for _, t := range planned[day] {
			if day.Equal(today) && t.Type == typeExp && t.Rule == "" {
				// A small, fixed spend today keeps the dashboard's safe-to-spend figure positive on any date.
				if t.Category != "Food" || t.AmountCents > 900 || foodToday {
					continue
				}
				foodToday = true
			}
			if t.Type == typeExp && balance[t.Source] < t.AmountCents {
				continue
			}
			d.Transactions = append(d.Transactions, t)
			apply(balance, t)
		}
		for _, tr := range []struct {
			day      int
			from, to string
			note     string
		}{{26, main, savings, "Monthly savings"}, {27, card, main, "Marketplace payout"}, {28, coaching, main, "Platform payout"}} {
			if day.Day() != min(tr.day, daysIn(day)) {
				continue
			}
			amount := balance[tr.from] / 100 * 100
			if tr.from == main {
				amount = min(30000, amount/2/100*100)
			}
			if amount < 1000 {
				continue
			}
			t := Transaction{Type: "transfer", AmountCents: amount, Date: day, Source: tr.from, ToSource: tr.to, Note: tr.note}
			d.Transactions = append(d.Transactions, t)
			apply(balance, t)
		}
	}
	if n := len(d.Transactions); n == 0 || !d.Transactions[n-1].Date.Equal(today) {
		d.Transactions = append(d.Transactions, Transaction{Type: typeExp, AmountCents: 380, Date: today, Source: main, Category: "Food", Note: "Coffee"})
	}
	sort.SliceStable(d.Transactions, func(i, j int) bool { return d.Transactions[i].Date.Before(d.Transactions[j].Date) })

	d.Goals = []Goal{
		goal("Emergency fund", 300000, thisMonth.AddDate(0, 8, 0), "#dc2626", "shield", 15000, firstMonth, today),
		goal("Summer trip", 80000, thisMonth.AddDate(0, 5, 0), "#0ea5e9", "plane", 6000, firstMonth, today),
	}
	return d
}

func goal(name string, target int64, deadline time.Time, color, icon string, monthly int64, first, today time.Time) Goal {
	g := Goal{Name: name, TargetCents: target, Deadline: deadline, Color: color, Icon: icon}
	for m := first; !m.After(today); m = m.AddDate(0, 1, 0) {
		day := date(m.Year(), m.Month(), min(27, daysIn(m)))
		if !day.After(today) {
			g.Contributions = append(g.Contributions, Contribution{AmountCents: monthly, Date: day, Note: "Monthly contribution"})
		}
	}
	return g
}

func apply(balance map[string]int64, t Transaction) {
	switch t.Type {
	case typeExp:
		balance[t.Source] -= t.AmountCents
	case typeInc:
		balance[t.Source] += t.AmountCents
	case "transfer":
		balance[t.Source] -= t.AmountCents
		balance[t.ToSource] += t.AmountCents
	}
}

func nextOccurrence(day int, today time.Time) time.Time {
	for d := today.AddDate(0, 0, 1); ; d = d.AddDate(0, 0, 1) {
		if d.Day() == min(day, daysIn(d)) {
			return d
		}
	}
}

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func daysIn(t time.Time) int { return date(t.Year(), t.Month()+1, 0).Day() }

func regularIfIncome(typ string) string {
	if typ == typeInc {
		return kindRegular
	}
	return ""
}
