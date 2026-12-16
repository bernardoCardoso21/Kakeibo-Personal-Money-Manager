package demo

import "time"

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

type Dataset struct {
	Sources      []Source
	Transactions []Transaction
	Rules        []Rule
	Goals        []Goal
	Budgets      []Budget
}

func Generate(seed int64, today time.Time) Dataset {
	return Dataset{}
}
