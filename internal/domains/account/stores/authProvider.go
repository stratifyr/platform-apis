package stores

import (
	"gofr.dev/pkg/gofr/http"
)

const (
	Google AuthProvider = iota
)

type AuthProvider int

func (a AuthProvider) String() string {
	var conversionMap = map[AuthProvider]string{
		Google: "GOOGLE",
	}

	return conversionMap[a]
}

func AuthProviderFromString(str string) (AuthProvider, error) {
	var conversionMap = map[string]AuthProvider{
		"GOOGLE": Google,
	}

	authProvider, ok := conversionMap[str]
	if !ok {
		return 0, http.ErrorEntityNotFound{Name: "auth-providers", Value: str}
	}

	return authProvider, nil
}
