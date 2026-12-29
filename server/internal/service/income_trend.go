package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/trend"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

type IncomeStream struct {
	ID         uuid.UUID
	Name       string
	Color      string
	Icon       string
	TotalCents int64
	ByMonth    []int64 // one amount per IncomeTrend.Months entry
	Stats      trend.Stats
}

type IncomeTrend struct {
	Months  []budget.Month
	Streams []IncomeStream
}

// IncomeTrend covers the given number of months up to end; a nil end means the current month.
func (s *Summaries) IncomeTrend(ctx context.Context, userID uuid.UUID, end *budget.Month, months int) (IncomeTrend, error) {
	if months < 3 || months > 24 {
		return IncomeTrend{}, &ValidationError{"months", "must be 3 to 24"}
	}
	current := budget.MonthOf(s.today())
	last := current
	if end != nil {
		last = *end
	}
	out := IncomeTrend{Months: trend.Window(last, months)}
	first := out.Months[0]
	if first.Year < 1 {
		return IncomeTrend{}, &ValidationError{"end", "the window must not start before 0001-01"}
	}
	rows, err := db.New(s.pool).IncomeByCategoryMonth(ctx, db.IncomeByCategoryMonthParams{
		UserID: userID, FromDate: pgDate(first.First()), ToDate: pgDate(last.Last()),
	})
	if err != nil {
		return IncomeTrend{}, err
	}
	index := make(map[budget.Month]int, months)
	for i, m := range out.Months {
		index[m] = i
	}
	for _, r := range rows {
		if n := len(out.Streams); n == 0 || out.Streams[n-1].ID != r.ID {
			out.Streams = append(out.Streams, IncomeStream{
				ID: r.ID, Name: r.Name, Color: r.Color, Icon: r.Icon, ByMonth: make([]int64, months),
			})
		}
		st := &out.Streams[len(out.Streams)-1]
		var ok bool
		if st.TotalCents, ok = addBounded(st.TotalCents, r.AmountCents); !ok {
			return IncomeTrend{}, errTotalsTooLarge
		}
		st.ByMonth[index[budget.MonthOf(r.Month.Time)]] = r.AmountCents
	}
	for i := range out.Streams {
		out.Streams[i].Stats = trend.Compute(out.Months, out.Streams[i].ByMonth, current)
	}
	return out, nil
}
