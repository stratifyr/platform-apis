package services

var (
	ErrInternal             = &Error{500, "something went wrong"}
	ErrInvalidCredentials   = &Error{401, "invalid username/password"}
	ErrInvalidPassword      = &Error{401, "invalid password"}
	ErrNoLinkedAuthProvider = &Error{401, "no linked auth provider account found, signup first"}
	ErrUsernameTaken        = &Error{400, "username is already taken"}
)

type Error struct {
	Code    int
	Message string
}

func (e *Error) Error() string   { return e.Message }
func (e *Error) StatusCode() int { return e.Code }
