package csvimport

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const duplicateWindow = 3 * 24 * time.Hour

// Keys returns one lower-case hex SHA-256 per row, "" for error rows.
func Keys(sourceID uuid.UUID, rows []Row) []string {
	keys := make([]string, len(rows))
	seen := map[string]int{}
	for i, r := range rows {
		if r.Err != "" {
			continue
		}
		// \x1f is a control character, which descriptions never hold.
		id := fmt.Sprintf("%s\x1f%s\x1f%d\x1f%s", sourceID, r.Date.Format(time.DateOnly), r.Cents, strings.ToLower(r.Description))
		// The position among identical rows keeps them apart and is stable when a later file overlaps this one.
		sum := sha256.Sum256(fmt.Appendf(nil, "%s\x1f%d", id, seen[id]))
		seen[id]++
		keys[i] = hex.EncodeToString(sum[:])
	}
	return keys
}

type Existing struct {
	ID    uuid.UUID
	Date  time.Time
	Cents int64 // signed from the point of view of the imported source
}

// MatchDuplicates maps row index → existing transaction; each existing one is used at most once.
// Rows are matched in file order to the nearest date within 3 days; skip may be nil.
func MatchDuplicates(rows []Row, skip func(i int) bool, existing []Existing) map[int]uuid.UUID {
	matches := map[int]uuid.UUID{}
	used := make([]bool, len(existing))
	for i, r := range rows {
		if r.Err != "" || skip != nil && skip(i) {
			continue
		}
		best, gap := -1, duplicateWindow
		for j, e := range existing {
			if used[j] || e.Cents != r.Cents {
				continue
			}
			if d := r.Date.Sub(e.Date).Abs(); d < gap || best < 0 && d == gap {
				best, gap = j, d
			}
		}
		if best >= 0 {
			used[best] = true
			matches[i] = existing[best].ID
		}
	}
	return matches
}
