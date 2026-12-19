package authproviders

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/config"
	gofrHTTP "gofr.dev/pkg/gofr/http"
	"google.golang.org/api/idtoken"
)

func NewGoogleClient(cfg config.Config) AuthProvider {
	return &google{
		clientID:     cfg.Get("GOOGLE_OAUTH_CLIENT_ID"),
		clientSecret: cfg.Get("GOOGLE_OAUTH_CLIENT_SECRET"),
		redirectURL:  cfg.Get("GOOGLE_OAUTH_REDIRECT_URL"),
	}
}

type google struct {
	clientID     string
	clientSecret string
	redirectURL  string
}

func (g *google) Authorize(ctx *gofr.Context, params map[string]string) (*User, error) {
	code, ok := params["code"]
	if !ok {
		return nil, gofrHTTP.ErrorMissingParam{Params: []string{"authProviderParams.code"}}
	}

	authCode, err := url.QueryUnescape(code)
	if err != nil {
		return nil, gofrHTTP.ErrorInvalidParam{Params: []string{"authProviderParams.code"}}
	}

	var form = make(url.Values)

	form.Set("client_id", g.clientID)
	form.Set("client_secret", g.clientSecret)
	form.Set("code", authCode)
	form.Set("redirect_uri", g.redirectURL)
	form.Set("grant_type", "authorization_code")

	resp, err := ctx.GetHTTPService("oauth2-googleapis").PostWithHeaders(ctx, "token", nil, []byte(form.Encode()),
		map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	if err != nil {
		ctx.Logger.Errorf("failed google POST /token, %v", map[string]any{
			"err":    err.Error(),
			"params": params,
		})

		return nil, ErrServiceUnavailable
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		ctx.Logger.Errorf("failed to read response from google POST /token, %v", map[string]any{
			"err": err.Error(),
		})

		return nil, ErrServiceUnavailable
	}

	if resp.StatusCode != http.StatusOK {
		var res struct {
			Error string `json:"error"`
		}

		if err = json.Unmarshal(body, &res); err != nil {
			ctx.Logger.Errorf("unexpected response from google POST /token, %v", map[string]any{
				"resp":         string(body),
				"unmarshalErr": err,
			})

			return nil, ErrServiceUnavailable
		}

		return nil, &Error{Code: resp.StatusCode, Message: res.Error}
	}

	var res struct {
		IDToken string `json:"id_token"`
	}

	if err = json.Unmarshal(body, &res); err != nil {
		ctx.Logger.Errorf("unexpected response from google POST /token, %v", map[string]any{
			"resp":         string(body),
			"unmarshalErr": err,
		})

		return nil, ErrServiceUnavailable
	}

	payload, err := idtoken.Validate(ctx, res.IDToken, g.clientID)
	if err != nil {
		return nil, ErrInvalidAuthProviderToken
	}

	sub := payload.Subject
	name, _ := payload.Claims["name"].(string)

	var email string

	emailVerified, _ := payload.Claims["email_verified"].(bool)
	if emailVerified {
		email, _ = payload.Claims["email"].(string)
	}

	return &User{
		ID:    sub,
		Name:  name,
		Email: email,
	}, nil
}
