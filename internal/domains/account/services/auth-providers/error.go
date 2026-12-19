package authproviders

var (
	ErrServiceUnavailable       = &Error{503, "service unavailable"}
	ErrUnsupportedAuthProvider  = &Error{500, "unsupported auth provider"}
	ErrInvalidAuthProviderToken = &Error{401, "invalid auth provider token"}
)

type Error struct {
	Code    int
	Message string
}

func (e *Error) Error() string   { return e.Message }
func (e *Error) StatusCode() int { return e.Code }
