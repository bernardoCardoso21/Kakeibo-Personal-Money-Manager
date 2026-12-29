package http

import (
	"context"
	nethttp "net/http"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

const refreshCookie = "kakeibo_refresh"

// API implements the generated strict server. Handlers decode, call a service and map the result.
type API struct {
	Auth         *service.Auth
	Sources      *service.Sources
	Categories   *service.Categories
	Transactions *service.Transactions
	Summaries    *service.Summaries
	Recurring    *service.Recurring
	Goals        *service.Goals
	NamedBudgets *service.NamedBudgets
	Imports      *service.Imports
	CookieSecure bool
	DemoMode     bool
}

func (a *API) Login(ctx context.Context, req gen.LoginRequestObject) (gen.LoginResponseObject, error) {
	b := req.Body
	mobile, err := isMobile(b.Client)
	if err != nil {
		return nil, err
	}
	s, err := a.Auth.Login(ctx, string(b.Email), b.Password)
	if err != nil {
		return nil, err
	}
	body, cookie := a.tokenResponse(s, mobile)
	return gen.Login200JSONResponse{Body: body, Headers: gen.Login200ResponseHeaders{SetCookie: cookie}}, nil
}

func (a *API) DemoLogin(ctx context.Context, req gen.DemoLoginRequestObject) (gen.DemoLoginResponseObject, error) {
	if !a.DemoMode {
		return nil, service.ErrNotFound
	}
	var client *gen.ClientKind
	if req.Body != nil {
		client = req.Body.Client
	}
	mobile, err := isMobile(client)
	if err != nil {
		return nil, err
	}
	s, err := a.Auth.DemoLogin(ctx)
	if err != nil {
		return nil, err
	}
	body, cookie := a.tokenResponse(s, mobile)
	return gen.DemoLogin200JSONResponse{Body: body, Headers: gen.DemoLogin200ResponseHeaders{SetCookie: cookie}}, nil
}

func (a *API) RefreshToken(ctx context.Context, req gen.RefreshTokenRequestObject) (gen.RefreshTokenResponseObject, error) {
	token, client := presentedToken(req.Params.KakeiboRefresh, req.Body)
	mobile, err := isMobile(client)
	if err != nil {
		return nil, err
	}
	s, err := a.Auth.Refresh(ctx, token)
	if err != nil {
		return nil, err
	}
	body, cookie := a.tokenResponse(s, mobile)
	return gen.RefreshToken200JSONResponse{Body: body, Headers: gen.RefreshToken200ResponseHeaders{SetCookie: cookie}}, nil
}

func (a *API) Logout(ctx context.Context, req gen.LogoutRequestObject) (gen.LogoutResponseObject, error) {
	token, _ := presentedToken(req.Params.KakeiboRefresh, req.Body)
	if err := a.Auth.Logout(ctx, token); err != nil {
		return nil, err
	}
	return gen.Logout204Response{}, nil
}

func (a *API) GetMe(ctx context.Context, _ gen.GetMeRequestObject) (gen.GetMeResponseObject, error) {
	u, err := a.Auth.Me(ctx, userID(ctx))
	if err != nil {
		return nil, err
	}
	return gen.GetMe200JSONResponse{Id: u.ID, Email: openapi_types.Email(u.Email), CreatedAt: u.CreatedAt.Time}, nil
}

func (a *API) tokenResponse(s service.Session, mobile bool) (gen.TokenResponse, *string) {
	body := gen.TokenResponse{
		AccessToken: s.AccessToken,
		TokenType:   gen.Bearer,
		ExpiresIn:   int(s.AccessExpiresIn / time.Second),
	}
	if mobile {
		body.RefreshToken = &s.RefreshToken
		return body, nil
	}
	c := refreshCookieHeader(s.RefreshToken, int(s.RefreshExpiresIn/time.Second), a.CookieSecure)
	return body, &c
}

func refreshCookieHeader(value string, maxAge int, secure bool) string {
	return (&nethttp.Cookie{
		Name:     refreshCookie,
		Value:    value,
		Path:     "/auth",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: nethttp.SameSiteStrictMode,
	}).String()
}

// presentedToken prefers the body token (mobile) over the cookie (web).
// A token sent in the body implies a mobile client unless the client says otherwise.
func presentedToken(cookie *string, body *gen.RefreshRequest) (string, *gen.ClientKind) {
	var client *gen.ClientKind
	if body != nil {
		client = body.Client
		if body.RefreshToken != nil && *body.RefreshToken != "" {
			if client == nil {
				m := gen.Mobile
				client = &m
			}
			return *body.RefreshToken, client
		}
	}
	if cookie != nil {
		return *cookie, client
	}
	return "", client
}

func isMobile(c *gen.ClientKind) (bool, error) {
	if c == nil {
		return false, nil
	}
	if !c.Valid() {
		return false, &service.ValidationError{Field: "client", Message: "must be web or mobile"}
	}
	return *c == gen.Mobile, nil
}
