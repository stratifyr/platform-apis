package middlewares

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"gofr.dev/pkg/gofr"
)

const (
	RoleAdmin = "ADMIN"

	bearerTokenParts = 2
)

var (
	ErrInvalidClaims = errors.New("invalid claims")
	ErrInvalidSub    = errors.New("invalid sub claim")
	ErrInvalidRole   = errors.New("invalid role claim")
)

//nolint:gochecknoglobals // static read-only lookup map
var publicAPIs = map[string]struct{}{
	"POST /login":  {},
	"POST /signup": {},
}

//nolint:gochecknoglobals // static route-role mapping
var rbacAPIs = map[string]string{
	"GET /market-holidays":         RoleAdmin,
	"POST /market-holidays":        RoleAdmin,
	"PATCH /market-holidays/{id}":  RoleAdmin,
	"DELETE /market-holidays/{id}": RoleAdmin,
	"GET /job-types":               RoleAdmin,
	"GET /jobs":                    RoleAdmin,
	"POST /jobs":                   RoleAdmin,
	"PATCH /jobs/{id}":             RoleAdmin,
	"DELETE /jobs/{id}":            RoleAdmin,
}

type contextKey string

const userIDKey contextKey = "userID"

type userClaims struct {
	UserID int
	Role   string
}

// Auth validates the JWT and enforces RBAC for all domains.
func Auth(app *gofr.App) func(http.Handler) http.Handler {
	jwtSecretKey, err := base64.StdEncoding.DecodeString(app.Config.Get("JWT_SECRET_KEY"))
	if err != nil {
		app.Logger().Fatalf("invalid JWT_SECRET_KEY: %v", err)
	}

	if len(jwtSecretKey) == 0 {
		app.Logger().Fatal("JWT_SECRET_KEY is required")
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			route := mux.CurrentRoute(r)
			if route == nil {
				next.ServeHTTP(w, r)
				return
			}

			pattern, err := route.GetPathTemplate()
			if err != nil {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			routeKey := r.Method + " " + pattern
			if _, isPublic := publicAPIs[routeKey]; isPublic {
				next.ServeHTTP(w, r)
				return
			}

			claims, err := validateJWTToken(r.Header.Get("Authorization"), jwtSecretKey)
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if requiredRole, isRestricted := rbacAPIs[routeKey]; isRestricted && claims.Role != requiredRole {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func validateJWTToken(authorization string, jwtSecretKey []byte) (*userClaims, error) {
	token, err := parseBearerToken(authorization, jwtSecretKey)
	if err != nil {
		return nil, err
	}

	mapClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidClaims
	}

	return claimsFromMap(mapClaims)
}

func parseBearerToken(authorization string, jwtSecretKey []byte) (*jwt.Token, error) {
	parts := strings.Split(authorization, " ")
	if len(parts) != bearerTokenParts || parts[0] != "Bearer" {
		return nil, ErrInvalidClaims
	}

	token, err := jwt.Parse(parts[1], func(_ *jwt.Token) (any, error) {
		return jwtSecretKey, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !token.Valid {
		return nil, ErrInvalidClaims
	}

	return token, nil
}

func claimsFromMap(mapClaims jwt.MapClaims) (*userClaims, error) {
	userIDStr, ok := mapClaims["sub"].(string)
	if !ok || userIDStr == "" {
		return nil, ErrInvalidSub
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		return nil, ErrInvalidSub
	}

	role, ok := mapClaims["role"].(string)
	if !ok || role == "" {
		return nil, ErrInvalidRole
	}

	return &userClaims{UserID: userID, Role: role}, nil
}

func GetUserID(ctx context.Context) int {
	userID, _ := ctx.Value(userIDKey).(int)

	return userID
}
