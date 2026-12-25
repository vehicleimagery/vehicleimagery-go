package vehicleimagery

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
)

// Error is an answer of the API with an error status.
type Error struct {
	StatusCode int
	Message    string

	// NotFound names the part of the path that does not exist, for example
	// "model". It is only set with status 404.
	NotFound string

	// Alternatives lists what exists at that place instead.
	Alternatives []string
}

func (e *Error) Error() string {
	return fmt.Sprintf("vehicleimagery: %s (status %d)", e.Message, e.StatusCode)
}

// IsNotFound reports whether err says that a car, view or color does not exist.
func IsNotFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.StatusCode == http.StatusNotFound
}

func newError(status int, body []byte) *Error {
	var answer struct {
		Message      string           `json:"error"`
		NotFound     string           `json:"not_found"`
		Alternatives map[string][]any `json:"alternatives"`
	}
	e := &Error{StatusCode: status, Message: http.StatusText(status)}
	if json.Unmarshal(body, &answer) != nil {
		return e
	}
	if answer.Message != "" {
		e.Message = answer.Message
	}
	e.NotFound = answer.NotFound
	kinds := make([]string, 0, len(answer.Alternatives))
	for kind := range answer.Alternatives {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	for _, kind := range kinds {
		for _, name := range answer.Alternatives[kind] {
			e.Alternatives = append(e.Alternatives, fmt.Sprint(name))
		}
	}
	return e
}

// retryable is true for network problems and for answers that can be different next time.
func retryable(err error) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.StatusCode == http.StatusTooManyRequests || e.StatusCode >= 500
	}
	return true
}
