package balance_test

import (
	"errors"
	"testing"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/balance"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
)

func TestAdjustmentFor(t *testing.T) {
	tests := []struct {
		name          string
		current       int64
		actual        int64
		wantNeeded    bool
		wantDirection balance.Direction
		wantCents     int64
	}{
		{"actual lower decreases", 100000, 95000, true, balance.Decrease, 5000},
		{"actual higher increases", 95000, 100000, true, balance.Increase, 5000},
		{"equal needs nothing", 12345, 12345, false, "", 0},
		{"negative current to zero increases", -2500, 0, true, balance.Increase, 2500},
		{"positive to negative decreases", 1000, -1000, true, balance.Decrease, 2000},
		{"one cent", 0, 1, true, balance.Increase, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adj, needed, err := balance.AdjustmentFor(money.EURCents(tt.current), money.EURCents(tt.actual))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if needed != tt.wantNeeded {
				t.Fatalf("needed = %v, want %v", needed, tt.wantNeeded)
			}
			if !needed {
				return
			}
			if adj.Direction != tt.wantDirection {
				t.Errorf("direction = %q, want %q", adj.Direction, tt.wantDirection)
			}
			if adj.Amount.Cents() != tt.wantCents {
				t.Errorf("amount = %d, want %d", adj.Amount.Cents(), tt.wantCents)
			}
			if adj.Amount.Currency() != money.EUR {
				t.Errorf("currency = %q, want EUR", adj.Amount.Currency())
			}
		})
	}
}

func TestAdjustmentForCurrencyMismatch(t *testing.T) {
	_, _, err := balance.AdjustmentFor(money.EURCents(100), money.New(100, "JPY"))
	if !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("err = %v, want ErrCurrencyMismatch", err)
	}
}

func TestDirectionApply(t *testing.T) {
	adj, _, err := balance.AdjustmentFor(money.EURCents(100000), money.EURCents(95000))
	if err != nil {
		t.Fatal(err)
	}
	got, err := adj.Apply(money.EURCents(100000))
	if err != nil {
		t.Fatal(err)
	}
	if got.Cents() != 95000 {
		t.Fatalf("Apply = %d, want 95000", got.Cents())
	}
}
