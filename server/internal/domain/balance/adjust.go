package balance

import "github.com/BernardoCardoso/kakeibo/server/internal/domain/money"

type Direction string

const (
	Increase Direction = "increase"
	Decrease Direction = "decrease"
)

// Adjustment is a reconciliation delta stored as a positive amount plus a direction (ADR-0003).
type Adjustment struct {
	Direction Direction
	Amount    money.Money
}

// AdjustmentFor returns the adjustment that moves current to actual. needed is false when they match.
func AdjustmentFor(current, actual money.Money) (adj Adjustment, needed bool, err error) {
	delta, err := actual.Sub(current)
	if err != nil {
		return Adjustment{}, false, err
	}
	switch {
	case delta.IsZero():
		return Adjustment{}, false, nil
	case delta.IsPositive():
		return Adjustment{Direction: Increase, Amount: delta}, true, nil
	default:
		amount, err := delta.Neg()
		if err != nil {
			return Adjustment{}, false, err
		}
		return Adjustment{Direction: Decrease, Amount: amount}, true, nil
	}
}

func (a Adjustment) Apply(b money.Money) (money.Money, error) {
	if a.Direction == Increase {
		return b.Add(a.Amount)
	}
	return b.Sub(a.Amount)
}
