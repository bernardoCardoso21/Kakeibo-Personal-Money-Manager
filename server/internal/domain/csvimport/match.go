package csvimport

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// DuplicateDays is how many days apart a row and an existing transaction may be to match.
const DuplicateDays = 3

const day = 24 * time.Hour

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
// Dates at most DuplicateDays apart match. Closer pairs are matched first, so that no row takes the exact
// match of another; then file order, then the order of existing. skip may be nil.
func MatchDuplicates(rows []Row, skip func(i int) bool, existing []Existing) map[int]uuid.UUID {
	byCents := map[int64][]Existing{}
	for _, e := range existing {
		byCents[e.Cents] = append(byCents[e.Cents], e)
	}
	matches := map[int]uuid.UUID{}
	used := map[uuid.UUID]bool{}
	for gap := time.Duration(0); gap <= DuplicateDays*day; gap += day {
		for i, r := range rows {
			if _, done := matches[i]; done || r.Err != "" || skip != nil && skip(i) {
				continue
			}
			for _, e := range byCents[r.Cents] {
				if !used[e.ID] && r.Date.Sub(e.Date).Abs() == gap {
					matches[i], used[e.ID] = e.ID, true
					break
				}
			}
		}
	}
	return matches
}
