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
	CookieSecure bool
}

func (a *API) Login(ctx context.Context, req gen.LoginRequestObject) (gen.LoginResponseObject, error) {
	b := req.Body
	if b.Email == "" {
		return nil, &service.ValidationError{Field: "email", Message: "is required"}
	}
	if b.Password == "" || len(b.Password) > 1024 {
		return nil, &service.ValidationError{Field: "password", Message: "must be 1 to 1024 characters"}
	}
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
	c := a.cookie(s.RefreshToken, int(s.RefreshExpiresIn/time.Second))
	return body, &c
}

func (a *API) cookie(value string, maxAge int) string {
	return (&nethttp.Cookie{
		Name:     refreshCookie,
		Value:    value,
		Path:     "/auth",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   a.CookieSecure,
		SameSite: nethttp.SameSiteStrictMode,
	}).String()
}

// presentedToken prefers the body token (mobile) over the cookie (web).
func presentedToken(cookie *string, body *gen.RefreshRequest) (string, *gen.ClientKind) {
	var client *gen.ClientKind
	if body != nil {
		client = body.Client
		if body.RefreshToken != nil && *body.RefreshToken != "" {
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

// clearCookieOnLogout expires the web refresh cookie after a logout.
func (a *API) clearCookieOnLogout(f gen.StrictHandlerFunc, operationID string) gen.StrictHandlerFunc {
	if operationID != "Logout" {
		return f
	}
	return func(ctx context.Context, w nethttp.ResponseWriter, r *nethttp.Request, req any) (any, error) {
		resp, err := f(ctx, w, r, req)
		if err == nil {
			w.Header().Set("Set-Cookie", a.cookie("", -1))
		}
		return resp, err
	}
}
