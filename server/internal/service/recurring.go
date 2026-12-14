package service

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/recurrence"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

// MaxBackfillDays bounds how far in the past a new rule may start; its past occurrences are posted at once.
const MaxBackfillDays = 366

type Recurring struct {
	pool *pgxpool.Pool
	now  func() time.Time
	loc  *time.Location
}

func NewRecurring(pool *pgxpool.Pool, now func() time.Time, loc *time.Location) *Recurring {
	return &Recurring{pool: pool, now: now, loc: loc}
}

type RecurringInput struct {
	Type       txn.Type
	Amount     money.Money
	SourceID   uuid.UUID
	CategoryID uuid.UUID
	IncomeKind *txn.IncomeKind
	Note       *string
	Frequency  recurrence.Frequency
	Interval   *int
	DayOfMonth *int
	Weekday    *int
	StartDate  time.Time
	EndDate    *time.Time
}

// RecurringPatch is a partial update. Fields with a ...Set flag are applied only when it is true; nil then clears them.
type RecurringPatch struct {
	Amount        *money.Money
	SourceID      *uuid.UUID
	CategoryID    *uuid.UUID
	IncomeKind    *txn.IncomeKind
	NoteSet       bool
	Note          *string
	Frequency     *recurrence.Frequency
	Interval      *int
	DayOfMonthSet bool
	DayOfMonth    *int
	WeekdaySet    bool
	Weekday       *int
	EndDateSet    bool
	EndDate       *time.Time
}

type Upcoming struct {
	Rule db.RecurringRule
	Date time.Time
}

type JobResult struct {
	RulesProcessed     int
	TransactionsPosted int
}

// rule is a recurring rule as the service reasons about it; Sched.Paused mirrors the stored flag.
type rule struct {
	Type       txn.Type
	Amount     money.Money
	SourceID   uuid.UUID
	CategoryID uuid.UUID
	IncomeKind *txn.IncomeKind
	Note       *string
	Sched      recurrence.Rule
	NextRun    time.Time
}

func (s *Recurring) today() time.Time {
	y, m, d := s.now().In(s.loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Recurring) List(ctx context.Context, userID uuid.UUID) ([]db.RecurringRule, error) {
	return db.New(s.pool).ListRecurringRules(ctx, userID)
}

func (s *Recurring) Get(ctx context.Context, userID, id uuid.UUID) (db.RecurringRule, error) {
	r, err := db.New(s.pool).GetRecurringRule(ctx, db.GetRecurringRuleParams{UserID: userID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.RecurringRule{}, ErrNotFound
	}
	return r, err
}

// Create stores a rule and posts its occurrences up to today, so a rule that starts in the past is backfilled.
func (s *Recurring) Create(ctx context.Context, userID uuid.UUID, in RecurringInput) (db.RecurringRule, error) {
	today := s.today()
	r := rule{
		Type: in.Type, Amount: in.Amount, SourceID: in.SourceID, CategoryID: in.CategoryID,
		IncomeKind: in.IncomeKind, Note: in.Note,
		Sched: recurrence.Rule{
			Frequency: in.Frequency, Interval: 1, DayOfMonth: deref(in.DayOfMonth), Weekday: deref(in.Weekday),
			Start: in.StartDate, End: in.EndDate,
		},
	}
	if in.Interval != nil {
		r.Sched.Interval = *in.Interval
	}
	r, err := r.validate()
	if err != nil {
		return db.RecurringRule{}, err
	}
	if in.StartDate.Before(today.AddDate(0, 0, -MaxBackfillDays)) {
		return db.RecurringRule{}, &ValidationError{"startDate", "must be at most 366 days in the past"}
	}
	r.NextRun, _ = recurrence.NextOccurrence(unbounded(r.Sched), r.Sched.Start.AddDate(0, 0, -1))

	var out db.RecurringRule
	err = inTx(ctx, s.pool, func(q *db.Queries) error {
		if err := checkRuleRefs(ctx, q, userID, r, true, true); err != nil {
			return err
		}
		row, err := q.CreateRecurringRule(ctx, db.CreateRecurringRuleParams{
			UserID: userID, Type: string(r.Type), AmountCents: r.Amount.Cents(), SourceID: r.SourceID,
			CategoryID: r.CategoryID, IncomeKind: incomeKind(r.IncomeKind), Note: text(r.Note),
			Frequency: string(r.Sched.Frequency), IntervalCount: int32(r.Sched.Interval),
			DayOfMonth: int2(r.Sched.DayOfMonth), Weekday: int2(r.Sched.Weekday), StartDate: pgDate(r.Sched.Start),
			EndDate: optDate(r.Sched.End), NextRunDate: pgDate(r.NextRun),
		})
		if err != nil {
			return err
		}
		out, _, err = postDue(ctx, q, row, today)
		return err
	})
	return out, err
}

// Update changes future occurrences only; posted occurrences are ordinary transactions.
func (s *Recurring) Update(ctx context.Context, userID, id uuid.UUID, p RecurringPatch) (db.RecurringRule, error) {
	return s.modify(ctx, userID, id, func(q *db.Queries, cur rule, today time.Time) (rule, error) {
		next, err := cur.apply(p).validate()
		if err != nil {
			return rule{}, err
		}
		if err := checkRuleRefs(ctx, q, userID, next, next.SourceID != cur.SourceID, next.CategoryID != cur.CategoryID); err != nil {
			return rule{}, err
		}
		// Occurrences still due (a held rule, or one the job has not reached today) stay due under the new
		// schedule. An ended rule owes nothing, so extending it restarts from today instead of back-posting.
		switch {
		case cur.ended(today):
			next.NextRun = reschedule(cur.Sched, next.Sched, cur.NextRun, today)
		case scheduleChanged(cur.Sched, next.Sched) && cur.NextRun.After(today):
			next.NextRun = reschedule(cur.Sched, next.Sched, cur.NextRun, today)
		}
		return next, nil
	})
}

func (s *Recurring) Pause(ctx context.Context, userID, id uuid.UUID) (db.RecurringRule, error) {
	return s.modify(ctx, userID, id, func(_ *db.Queries, cur rule, _ time.Time) (rule, error) {
		cur.Sched.Paused = true
		return cur, nil
	})
}

// Resume skips the occurrences that fell while the rule was paused.
func (s *Recurring) Resume(ctx context.Context, userID, id uuid.UUID) (db.RecurringRule, error) {
	return s.modify(ctx, userID, id, func(_ *db.Queries, cur rule, today time.Time) (rule, error) {
		if !cur.Sched.Paused {
			return cur, nil
		}
		cur.Sched.Paused = false
		cur.NextRun = reschedule(cur.Sched, cur.Sched, cur.NextRun, today)
		return cur, nil
	})
}

func (s *Recurring) modify(ctx context.Context, userID, id uuid.UUID, change func(*db.Queries, rule, time.Time) (rule, error)) (db.RecurringRule, error) {
	today := s.today()
	var out db.RecurringRule
	err := inTx(ctx, s.pool, func(q *db.Queries) error {
		row, err := q.LockRecurringRule(ctx, db.LockRecurringRuleParams{UserID: userID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		next, err := change(q, ruleFromRow(row), today)
		if err != nil {
			return err
		}
		row, err = q.UpdateRecurringRule(ctx, db.UpdateRecurringRuleParams{
			AmountCents: next.Amount.Cents(), SourceID: next.SourceID, CategoryID: next.CategoryID,
			IncomeKind: incomeKind(next.IncomeKind), Note: text(next.Note), Frequency: string(next.Sched.Frequency),
			IntervalCount: int32(next.Sched.Interval), DayOfMonth: int2(next.Sched.DayOfMonth),
			Weekday: int2(next.Sched.Weekday), EndDate: optDate(next.Sched.End), NextRunDate: pgDate(next.NextRun),
			Paused: next.Sched.Paused, UserID: userID, ID: id,
		})
		if err != nil {
			return err
		}
		out, _, err = postDue(ctx, q, row, today)
		return err
	})
	return out, err
}

// Delete removes a rule; its posted occurrences stay as ordinary transactions.
func (s *Recurring) Delete(ctx context.Context, userID, id uuid.UUID) error {
	n, err := db.New(s.pool).DeleteRecurringRule(ctx, db.DeleteRecurringRuleParams{UserID: userID, ID: id})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Upcoming lists the unposted occurrences of active rules from today through today+days-1.
func (s *Recurring) Upcoming(ctx context.Context, userID uuid.UUID, days int) ([]Upcoming, error) {
	if days < 1 || days > 366 {
		return nil, &ValidationError{"days", "must be between 1 and 366"}
	}
	today := s.today()
	return upcoming(ctx, db.New(s.pool), userID, today, today.AddDate(0, 0, days-1))
}

func upcoming(ctx context.Context, q *db.Queries, userID uuid.UUID, from, to time.Time) ([]Upcoming, error) {
	rows, err := q.ListActiveRecurringRules(ctx, db.ListActiveRecurringRulesParams{UserID: userID})
	if err != nil {
		return nil, err
	}
	out := []Upcoming{}
	for _, row := range rows {
		for _, d := range pending(row, from, to) {
			out = append(out, Upcoming{Rule: row, Date: d})
		}
	}
	slices.SortStableFunc(out, func(a, b Upcoming) int {
		if c := a.Date.Compare(b.Date); c != 0 {
			return c
		}
		return bytes.Compare(a.Rule.ID[:], b.Rule.ID[:])
	})
	return out, nil
}

// pending returns the occurrences of row in [from, to] that are not posted yet (on or after nextRunDate).
func pending(row db.RecurringRule, from, to time.Time) []time.Time {
	r := ruleFromRow(row)
	if r.NextRun.After(from) {
		from = r.NextRun
	}
	return recurrence.OccurrencesBetween(r.Sched, from, to)
}

// RecurringIncome is the ExpectedIncome of SPEC §4.4: every unposted occurrence of an active income rule in m.
type RecurringIncome struct{}

func (RecurringIncome) ExpectedIncome(ctx context.Context, q *db.Queries, userID uuid.UUID, m budget.Month, _ time.Time) (int64, error) {
	rows, err := q.ListActiveRecurringRules(ctx, db.ListActiveRecurringRulesParams{
		UserID: userID, Type: pgtype.Text{String: string(txn.Income), Valid: true},
	})
	if err != nil {
		return 0, err
	}
	var total int64
	for _, row := range rows {
		for range pending(row, m.First(), m.Last()) {
			var ok bool
			if total, ok = addBounded(total, row.AmountCents); !ok {
				return 0, errTotalsTooLarge
			}
		}
	}
	return total, nil
}

// RunDue posts every due occurrence for every user, one rule per database transaction. It is safe to run
// concurrently with itself and with edits: each rule is locked and its posts are idempotent.
func (s *Recurring) RunDue(ctx context.Context) (JobResult, error) {
	today := s.today()
	due, err := db.New(s.pool).ListDueRecurringRules(ctx, pgDate(today))
	if err != nil {
		return JobResult{}, err
	}
	var res JobResult
	var errs []error
	for _, d := range due {
		var posted int
		var handled bool
		err := inTx(ctx, s.pool, func(q *db.Queries) error {
			row, err := q.LockRecurringRule(ctx, db.LockRecurringRuleParams{UserID: d.UserID, ID: d.ID})
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			before := row.NextRunDate
			row, posted, err = postDue(ctx, q, row, today)
			handled = row.NextRunDate != before
			return err
		})
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if handled {
			res.RulesProcessed++
			res.TransactionsPosted += posted
		}
	}
	return res, errors.Join(errs...)
}

// postDue posts the rule's occurrences from nextRunDate through today and advances nextRunDate past today.
// The caller holds the rule's row lock. A rule whose source or category is archived is held: nothing is
// posted and nextRunDate stays, so the occurrences are posted once both are active again.
func postDue(ctx context.Context, q *db.Queries, row db.RecurringRule, today time.Time) (db.RecurringRule, int, error) {
	r := ruleFromRow(row)
	if r.Sched.Paused || r.NextRun.After(today) {
		return row, 0, nil
	}
	dates := recurrence.OccurrencesBetween(r.Sched, r.NextRun, today)
	posted := 0
	if len(dates) > 0 {
		active, err := refsActive(ctx, q, row)
		if err != nil || !active {
			return row, 0, err
		}
		adds := r.IncomeKind != nil && *r.IncomeKind == txn.Extra
		for _, d := range dates {
			n, err := q.PostOccurrence(ctx, db.PostOccurrenceParams{
				UserID: row.UserID, Type: row.Type, AmountCents: row.AmountCents, Date: pgDate(d),
				SourceID: row.SourceID, CategoryID: uuid.NullUUID{UUID: row.CategoryID, Valid: true},
				IncomeKind: row.IncomeKind, AddsToBudget: adds, Note: row.Note,
				RecurringRuleID: uuid.NullUUID{UUID: row.ID, Valid: true},
			})
			if err != nil {
				return row, 0, err
			}
			posted += int(n)
		}
	}
	next, _ := recurrence.NextOccurrence(unbounded(r.Sched), today)
	if err := q.SetRecurringNextRun(ctx, db.SetRecurringNextRunParams{NextRunDate: pgDate(next), UserID: row.UserID, ID: row.ID}); err != nil {
		return row, 0, err
	}
	row.NextRunDate = pgDate(next)
	return row, posted, nil
}

// refsActive locks the rule's source and category the way a manual transaction does and reports whether both are active.
func refsActive(ctx context.Context, q *db.Queries, row db.RecurringRule) (bool, error) {
	archivedAt, err := q.LockSource(ctx, db.LockSourceParams{UserID: row.UserID, ID: row.SourceID})
	if err != nil || archivedAt.Valid {
		return false, err
	}
	c, err := q.LockCategoryShare(ctx, db.LockCategoryShareParams{UserID: row.UserID, ID: row.CategoryID})
	if err != nil {
		return false, err
	}
	return !c.ArchivedAt.Valid, nil
}

// checkRuleRefs validates the referenced source and category: missing is a client error, archived a conflict.
func checkRuleRefs(ctx context.Context, q *db.Queries, userID uuid.UUID, r rule, source, category bool) error {
	if source {
		archivedAt, err := q.LockSource(ctx, db.LockSourceParams{UserID: userID, ID: r.SourceID})
		if errors.Is(err, pgx.ErrNoRows) {
			return &ValidationError{"sourceId", "does not exist"}
		}
		if err != nil {
			return err
		}
		if archivedAt.Valid {
			return &ConflictError{"The source is archived; unarchive it first."}
		}
	}
	if category {
		return checkCategory(ctx, q, userID, txn.Txn{Type: r.Type, CategoryID: &r.CategoryID})
	}
	return nil
}

// validate checks the rule like a transaction it would post plus its schedule, and returns it with the note normalised.
func (r rule) validate() (rule, error) {
	t, err := txn.NewEntry(txn.EntryInput{
		Type: r.Type, Amount: r.Amount, Date: r.Sched.Start, SourceID: r.SourceID, CategoryID: r.CategoryID,
		IncomeKind: r.IncomeKind, Note: r.Note,
	})
	if err != nil {
		return rule{}, domainError(err)
	}
	r.Note = t.Note
	return r, scheduleError(r.Sched.Validate())
}

func scheduleError(err error) error {
	switch {
	case errors.Is(err, recurrence.ErrInvalidFrequency):
		return &ValidationError{"frequency", "must be daily, weekly, monthly or yearly"}
	case errors.Is(err, recurrence.ErrInvalidInterval):
		return &ValidationError{"interval", "must be between 1 and 1000"}
	case errors.Is(err, recurrence.ErrInvalidDay):
		return &ValidationError{"dayOfMonth", "must be 1-31 and only set on monthly or yearly rules"}
	case errors.Is(err, recurrence.ErrInvalidWeekday):
		return &ValidationError{"weekday", "must be 1-7 and only set on weekly rules"}
	case errors.Is(err, recurrence.ErrEndBeforeStart):
		return &ValidationError{"endDate", "must not be before startDate"}
	default:
		return err
	}
}

func (r rule) apply(p RecurringPatch) rule {
	if p.Amount != nil {
		r.Amount = *p.Amount
	}
	if p.SourceID != nil {
		r.SourceID = *p.SourceID
	}
	if p.CategoryID != nil {
		r.CategoryID = *p.CategoryID
	}
	if p.IncomeKind != nil {
		r.IncomeKind = p.IncomeKind
	}
	if p.NoteSet {
		r.Note = p.Note
	}
	if p.Frequency != nil {
		r.Sched.Frequency = *p.Frequency
	}
	if p.Interval != nil {
		r.Sched.Interval = *p.Interval
	}
	if p.DayOfMonthSet {
		r.Sched.DayOfMonth = deref(p.DayOfMonth)
	}
	if p.WeekdaySet {
		r.Sched.Weekday = deref(p.Weekday)
	}
	if p.EndDateSet {
		r.Sched.End = p.EndDate
	}
	return r
}

func scheduleChanged(a, b recurrence.Rule) bool {
	return a.Frequency != b.Frequency || a.Interval != b.Interval || a.DayOfMonth != b.DayOfMonth || a.Weekday != b.Weekday
}

// reschedule returns the new schedule's first occurrence on or after today, or strictly after today when
// today's occurrence of the old schedule was already handled, so one posted and then deleted is never re-posted.
func reschedule(old, cur recurrence.Rule, oldNext, today time.Time) time.Time {
	after := today.AddDate(0, 0, -1)
	if oldNext.After(today) && occursOn(old, today) {
		after = today
	}
	next, _ := recurrence.NextOccurrence(unbounded(cur), after)
	return next
}

func occursOn(s recurrence.Rule, d time.Time) bool {
	next, ok := recurrence.NextOccurrence(unbounded(s), d.AddDate(0, 0, -1))
	return ok && next.Equal(d)
}

// ended reports a rule past its end date whose nextRunDate has fallen behind today.
func (r rule) ended(today time.Time) bool {
	return r.Sched.End != nil && r.NextRun.After(*r.Sched.End) && !r.NextRun.After(today)
}

// unbounded drops the end date and pause so a valid schedule always has a next occurrence. nextRunDate is kept
// on that schedule; the end date only limits what is posted.
func unbounded(s recurrence.Rule) recurrence.Rule {
	s.End = nil
	s.Paused = false
	return s
}

func ruleFromRow(row db.RecurringRule) rule {
	r := rule{
		Type: txn.Type(row.Type), Amount: money.EURCents(row.AmountCents), SourceID: row.SourceID,
		CategoryID: row.CategoryID, NextRun: row.NextRunDate.Time,
		Sched: recurrence.Rule{
			Frequency: recurrence.Frequency(row.Frequency), Interval: int(row.IntervalCount),
			DayOfMonth: int(row.DayOfMonth.Int16), Weekday: int(row.Weekday.Int16),
			Start: row.StartDate.Time, Paused: row.Paused,
		},
	}
	if row.IncomeKind.Valid {
		k := txn.IncomeKind(row.IncomeKind.String)
		r.IncomeKind = &k
	}
	if row.Note.Valid {
		n := row.Note.String
		r.Note = &n
	}
	if row.EndDate.Valid {
		e := row.EndDate.Time
		r.Sched.End = &e
	}
	return r
}

func inTx(ctx context.Context, pool *pgxpool.Pool, fn func(*db.Queries) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(db.New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func deref(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func int2(v int) pgtype.Int2 {
	if v == 0 {
		return pgtype.Int2{}
	}
	return pgtype.Int2{Int16: int16(v), Valid: true}
}

func optDate(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}
