package money_test

import (
	"errors"
	"math"
	"testing"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
)

func TestNewAndAccessors(t *testing.T) {
	m := money.New(1234, money.EUR)
	if m.Cents() != 1234 {
		t.Fatalf("Cents() = %d, want 1234", m.Cents())
	}
	if m.Currency() != money.EUR {
		t.Fatalf("Currency() = %q, want EUR", m.Currency())
	}
	if got := money.EURCents(-5); got != money.New(-5, money.EUR) {
		t.Fatalf("EURCents(-5) = %v", got)
	}
}

func TestPredicates(t *testing.T) {
	tests := []struct {
		cents        int64
		zero, neg    bool
		positiveWant bool
	}{
		{0, true, false, false},
		{1, false, false, true},
		{-1, false, true, false},
	}
	for _, tt := range tests {
		m := money.EURCents(tt.cents)
		if m.IsZero() != tt.zero || m.IsNegative() != tt.neg || m.IsPositive() != tt.positiveWant {
			t.Errorf("%d: IsZero=%v IsNegative=%v IsPositive=%v", tt.cents, m.IsZero(), m.IsNegative(), m.IsPositive())
		}
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name    string
		a, b    money.Money
		want    money.Money
		wantErr error
	}{
		{"positive", money.EURCents(1250), money.EURCents(750), money.EURCents(2000), nil},
		{"with negative", money.EURCents(1000), money.EURCents(-1250), money.EURCents(-250), nil},
		{"zero", money.EURCents(0), money.EURCents(0), money.EURCents(0), nil},
		{"max boundary", money.EURCents(math.MaxInt64 - 1), money.EURCents(1), money.EURCents(math.MaxInt64), nil},
		{"overflow", money.EURCents(math.MaxInt64), money.EURCents(1), money.Money{}, money.ErrOverflow},
		{"underflow", money.EURCents(math.MinInt64), money.EURCents(-1), money.Money{}, money.ErrOverflow},
		{"currency mismatch", money.EURCents(1), money.New(1, "JPY"), money.Money{}, money.ErrCurrencyMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Add(tt.b)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSub(t *testing.T) {
	tests := []struct {
		name    string
		a, b    money.Money
		want    money.Money
		wantErr error
	}{
		{"positive", money.EURCents(2000), money.EURCents(750), money.EURCents(1250), nil},
		{"goes negative", money.EURCents(1000), money.EURCents(1250), money.EURCents(-250), nil},
		{"minus negative", money.EURCents(1000), money.EURCents(-1), money.EURCents(1001), nil},
		{"min boundary", money.EURCents(math.MinInt64 + 1), money.EURCents(1), money.EURCents(math.MinInt64), nil},
		{"overflow", money.EURCents(math.MaxInt64), money.EURCents(-1), money.Money{}, money.ErrOverflow},
		{"underflow", money.EURCents(math.MinInt64), money.EURCents(1), money.Money{}, money.ErrOverflow},
		{"sub MinInt64", money.EURCents(0), money.EURCents(math.MinInt64), money.Money{}, money.ErrOverflow},
		{"currency mismatch", money.EURCents(1), money.New(1, "JPY"), money.Money{}, money.ErrCurrencyMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Sub(tt.b)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNeg(t *testing.T) {
	got, err := money.EURCents(1250).Neg()
	if err != nil || got != money.EURCents(-1250) {
		t.Fatalf("Neg(1250) = %v, %v", got, err)
	}
	if _, err := money.EURCents(math.MinInt64).Neg(); !errors.Is(err, money.ErrOverflow) {
		t.Fatalf("Neg(MinInt64) err = %v, want ErrOverflow", err)
	}
}

func TestSum(t *testing.T) {
	got, err := money.Sum(money.EUR, money.EURCents(100), money.EURCents(250), money.EURCents(-50))
	if err != nil || got != money.EURCents(300) {
		t.Fatalf("Sum = %v, %v", got, err)
	}
	empty, err := money.Sum(money.EUR)
	if err != nil || empty != money.EURCents(0) {
		t.Fatalf("Sum() = %v, %v", empty, err)
	}
	if _, err := money.Sum(money.EUR, money.EURCents(math.MaxInt64), money.EURCents(1)); !errors.Is(err, money.ErrOverflow) {
		t.Fatalf("Sum overflow err = %v", err)
	}
	if _, err := money.Sum(money.EUR, money.New(1, "JPY")); !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("Sum mismatch err = %v", err)
	}
}

// pt-PT (CLDR): "," decimal, no-break space grouping only from 5 integer digits, "€" suffix.
func TestFormat(t *testing.T) {
	const nbsp = " "
	tests := []struct {
		cents int64
		want  string
	}{
		{0, "0,00" + nbsp + "€"},
		{5, "0,05" + nbsp + "€"},
		{-5, "-0,05" + nbsp + "€"},
		{1250, "12,50" + nbsp + "€"},
		{-1250, "-12,50" + nbsp + "€"},
		{99999, "999,99" + nbsp + "€"},
		{123456, "1234,56" + nbsp + "€"},
		{1234567, "12" + nbsp + "345,67" + nbsp + "€"},
		{123456789, "1" + nbsp + "234" + nbsp + "567,89" + nbsp + "€"},
		{math.MinInt64, "-92" + nbsp + "233" + nbsp + "720" + nbsp + "368" + nbsp + "547" + nbsp + "758,08" + nbsp + "€"},
	}
	for _, tt := range tests {
		m := money.EURCents(tt.cents)
		if got := m.Format(); got != tt.want {
			t.Errorf("Format(%d) = %q, want %q", tt.cents, got, tt.want)
		}
		if got := m.String(); got != tt.want {
			t.Errorf("String(%d) = %q, want %q", tt.cents, got, tt.want)
		}
	}
}

func TestFormatOtherCurrencyUsesCode(t *testing.T) {
	if got, want := money.New(1250, "USD").Format(), "12,50 USD"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
