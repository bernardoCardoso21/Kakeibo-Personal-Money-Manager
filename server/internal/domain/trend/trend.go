package trend

import "github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"

const compared = 3

// Stats describes one stream over a window. Only complete months count, so a month still running
// never looks like a drop.
type Stats struct {
	AverageCents  *int64   // nil with no complete month
	ChangePercent *float64 // nil when there is nothing to compare
}

// Window returns the n months ending at end, oldest first.
func Window(end budget.Month, n int) []budget.Month {
	out := make([]budget.Month, n)
	for i := n - 1; i >= 0; i-- {
		out[i] = end
		end = end.Prev()
	}
	return out
}

// Compute reads cents[i] as the income of months[i]; months are consecutive, oldest first.
func Compute(months []budget.Month, cents []int64, current budget.Month) Stats {
	complete := 0
	for complete < len(months) && months[complete].Before(current) {
		complete++
	}
	if complete == 0 {
		return Stats{}
	}
	cents = cents[:complete]
	avg := average(cents)
	out := Stats{AverageCents: &avg}
	if complete < 2*compared {
		return out
	}
	recent := sum(cents[complete-compared:])
	before := sum(cents[complete-2*compared : complete-compared])
	if before == 0 {
		return out
	}
	change := float64(recent-before) * 100 / float64(before)
	out.ChangePercent = &change
	return out
}

// average divides before adding, because 24 very large months don't fit in an int64 sum.
func average(cents []int64) int64 {
	n := int64(len(cents))
	var whole, rest int64
	for _, c := range cents {
		whole += c / n
		rest += c % n
	}
	return whole + (2*rest+n)/(2*n)
}

func sum(cents []int64) int64 {
	var total int64
	for _, c := range cents {
		total += c
	}
	return total
}
