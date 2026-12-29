package tax

import "errors"

const (
	MaxRateBps    = 10_000
	maxTotalCents = 1_000_000_000_000_000_000
)

var ErrTooLarge = errors.New("tax: totals exceed 10^18 cents")

type Reserve struct{ SetAsideCents, PaymentsCents, ReserveCents int64 }

// SetAside rounds up to the cent. Splitting the income keeps the product within int64 for any total.
func SetAside(incomeCents int64, rateBps int) int64 {
	rate := int64(rateBps)
	whole, rest := incomeCents/MaxRateBps, incomeCents%MaxRateBps
	return whole*rate + (rest*rate+MaxRateBps-1)/MaxRateBps
}

func Compute(setAsides []int64, paymentsCents int64) (Reserve, error) {
	if paymentsCents > maxTotalCents {
		return Reserve{}, ErrTooLarge
	}
	r := Reserve{PaymentsCents: paymentsCents}
	for _, c := range setAsides {
		if c > maxTotalCents-r.SetAsideCents {
			return Reserve{}, ErrTooLarge
		}
		r.SetAsideCents += c
	}
	r.ReserveCents = max(0, r.SetAsideCents-r.PaymentsCents)
	return r, nil
}
