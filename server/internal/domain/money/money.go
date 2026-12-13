package money

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

type Currency string

const EUR Currency = "EUR"

var (
	ErrCurrencyMismatch = errors.New("money: currency mismatch")
	ErrOverflow         = errors.New("money: int64 overflow")
)

type Money struct {
	cents    int64
	currency Currency
}

func New(cents int64, c Currency) Money { return Money{cents: cents, currency: c} }

func EURCents(cents int64) Money { return New(cents, EUR) }

func (m Money) Cents() int64       { return m.cents }
func (m Money) Currency() Currency { return m.currency }
func (m Money) IsZero() bool       { return m.cents == 0 }
func (m Money) IsNegative() bool   { return m.cents < 0 }
func (m Money) IsPositive() bool   { return m.cents > 0 }

func (m Money) Add(o Money) (Money, error) {
	if m.currency != o.currency {
		return Money{}, ErrCurrencyMismatch
	}
	if (o.cents > 0 && m.cents > math.MaxInt64-o.cents) || (o.cents < 0 && m.cents < math.MinInt64-o.cents) {
		return Money{}, ErrOverflow
	}
	return New(m.cents+o.cents, m.currency), nil
}

func (m Money) Sub(o Money) (Money, error) {
	if m.currency != o.currency {
		return Money{}, ErrCurrencyMismatch
	}
	if (o.cents < 0 && m.cents > math.MaxInt64+o.cents) || (o.cents > 0 && m.cents < math.MinInt64+o.cents) {
		return Money{}, ErrOverflow
	}
	return New(m.cents-o.cents, m.currency), nil
}

func (m Money) Neg() (Money, error) {
	if m.cents == math.MinInt64 {
		return Money{}, ErrOverflow
	}
	return New(-m.cents, m.currency), nil
}

func Sum(c Currency, ms ...Money) (Money, error) {
	total := New(0, c)
	for _, m := range ms {
		var err error
		if total, err = total.Add(m); err != nil {
			return Money{}, err
		}
	}
	return total, nil
}

func (m Money) String() string { return m.Format() }

// Format renders pt-PT style: "12 345,67 €". CLDR pt-PT only groups integer parts of 5+ digits.
func (m Money) Format() string {
	const nbsp = " "
	abs := uint64(m.cents)
	if m.cents < 0 {
		abs = -abs
	}
	intPart := strconv.FormatUint(abs/100, 10)
	if len(intPart) >= 5 {
		var b strings.Builder
		lead := len(intPart) % 3
		if lead > 0 {
			b.WriteString(intPart[:lead])
		}
		for i := lead; i < len(intPart); i += 3 {
			if b.Len() > 0 {
				b.WriteString(nbsp)
			}
			b.WriteString(intPart[i : i+3])
		}
		intPart = b.String()
	}
	frac := abs % 100
	sign := ""
	if m.cents < 0 {
		sign = "-"
	}
	symbol := string(m.currency)
	if m.currency == EUR {
		symbol = "€"
	}
	return sign + intPart + "," + string(rune('0'+frac/10)) + string(rune('0'+frac%10)) + nbsp + symbol
}
