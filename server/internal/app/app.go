// Package app wires the HTTP router, services and auth from a database pool and options.
package app

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	apphttp "github.com/BernardoCardoso/kakeibo/server/internal/http"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

type Options struct {
	JWTSecret      []byte
	CookieSecure   bool
	Location       *time.Location // default Europe/Lisbon
	Now            func() time.Time
	AccessTTL      time.Duration // default 15 minutes
	RefreshTTL     time.Duration // default 30 days
	LoginLimit     int           // attempts per LoginWindow per client IP; default 5
	LoginWindow    time.Duration // default 1 minute
	ExpectedIncome service.ExpectedIncome
	DemoMode       bool
	WriteLimit     int    // demo mode: write requests per LoginWindow per client IP; default 60
	DemoLoginLimit int    // demo mode: POST /auth/demo per LoginWindow per client IP; default 10
	JobSecret      []byte // X-Job-Secret for POST /internal/jobs/recurring:run; empty disables the endpoint
}

func (o *Options) setDefaults() error {
	if o.Location == nil {
		loc, err := time.LoadLocation("Europe/Lisbon")
		if err != nil {
			return err
		}
		o.Location = loc
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.AccessTTL == 0 {
		o.AccessTTL = 15 * time.Minute
	}
	if o.RefreshTTL == 0 {
		o.RefreshTTL = 30 * 24 * time.Hour
	}
	if o.LoginLimit == 0 {
		o.LoginLimit = 5
	}
	if o.LoginWindow == 0 {
		o.LoginWindow = time.Minute
	}
	if o.ExpectedIncome == nil {
		o.ExpectedIncome = service.RecurringIncome{}
	}
	return nil
}

func New(pool *pgxpool.Pool, opts Options) (http.Handler, error) {
	if err := opts.setDefaults(); err != nil {
		return nil, err
	}
	tokens, err := auth.NewTokenIssuer(opts.JWTSecret, opts.AccessTTL, opts.Now)
	if err != nil {
		return nil, err
	}
	return apphttp.NewRouter(apphttp.Deps{
		API: &apphttp.API{
			Auth:         service.NewAuth(pool, tokens, opts.RefreshTTL, opts.Now),
			Sources:      service.NewSources(pool, opts.Now, opts.Location),
			Categories:   service.NewCategories(pool),
			Transactions: service.NewTransactions(pool),
			Summaries:    service.NewSummaries(pool, opts.Now, opts.Location, opts.ExpectedIncome),
			Recurring:    service.NewRecurring(pool, opts.Now, opts.Location),
			Goals:        service.NewGoals(pool, opts.Now, opts.Location),
			CookieSecure: opts.CookieSecure,
		},
		Tokens:    tokens,
		Login:     auth.NewLimiter(opts.LoginLimit, opts.LoginWindow, opts.Now),
		JobSecret: opts.JobSecret,
		Ready:     pool.Ping,
	}), nil
}
