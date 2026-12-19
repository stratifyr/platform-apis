package services

var ErrInvalidStatusChange = &Error{400, "invalid status change"}

type Error struct {
	httpCode int
	message  string
}

func (e *Error) Error() string {
	return e.message
}

func (e *Error) StatusCode() int {
	return e.httpCode
}
