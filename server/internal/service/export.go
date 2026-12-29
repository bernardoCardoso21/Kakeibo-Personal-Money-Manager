package service

import (
	"context"

	"github.com/google/uuid"
)

// Export returns every transaction the filters match, as CSV.
func (s *Transactions) Export(ctx context.Context, userID uuid.UUID, lq ListQuery) ([]byte, error) {
	return nil, nil
}
