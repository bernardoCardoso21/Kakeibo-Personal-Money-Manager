package txn

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Cursor marks the last row of a page in (date desc, id desc) order.
type Cursor struct {
	Date time.Time
	ID   uuid.UUID
}

func (c Cursor) Encode() string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.Date.Format(time.DateOnly) + "|" + c.ID.String()))
}

func DecodeCursor(s string) (Cursor, error) {
	bad := invalid("cursor", "is not a valid cursor")
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return Cursor{}, bad
	}
	date, id, ok := strings.Cut(string(raw), "|")
	if !ok {
		return Cursor{}, bad
	}
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return Cursor{}, bad
	}
	u, err := uuid.Parse(id)
	if err != nil {
		return Cursor{}, bad
	}
	return Cursor{Date: d, ID: u}, nil
}

type Filter struct {
	From, To           *time.Time
	MinCents, MaxCents *int64
}

func (f Filter) Validate() error {
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return invalid("from", "must not be after to")
	}
	if f.MinCents != nil && *f.MinCents < 0 {
		return invalid("minCents", "must not be negative")
	}
	if f.MaxCents != nil && *f.MaxCents < 0 {
		return invalid("maxCents", "must not be negative")
	}
	if f.MinCents != nil && f.MaxCents != nil && *f.MinCents > *f.MaxCents {
		return invalid("minCents", "must not be above maxCents")
	}
	return nil
}
