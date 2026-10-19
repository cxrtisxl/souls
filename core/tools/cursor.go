package tools

const CURSOR_SEPARATOR = "|"

type CursorError struct {
	Code    int
	Message string
}

func (e *CursorError) Error() string {
	return e.Message
}

type CursorResponse[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next,omitempty"`
}
