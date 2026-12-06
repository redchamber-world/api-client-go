// Package redchamber provides the error types of the RedChamber World API client for Go.
package redchamber

// RedChamberError is a request the API refused, or an answer that is not what this version of
// the library expects: every error the client returns for one is this, or one of its three
// kinds below — each holds it, so errors.As finds it in all of them. Message is the API's own
// sentence, StatusCode the answer's status and Code the API's error code ("" when it names
// none). RetryAfter is the number of seconds the answer's Retry-After header says to wait — nil
// when it has none — and Body the answer's JSON body as data — nil when it has none: every
// fact the API sends with a refusal is in it. Err is what did not fit, for an answer that is
// not what the library expects — nil for a refusal.
type RedChamberError struct {
	Message    string
	StatusCode int
	Code       string
	RetryAfter *int
	Body       interface{}
	Err        error
}

// Error gives the API's own sentence.
func (e *RedChamberError) Error() string {
	return e.Message
}

// Unwrap gives what did not fit, for an answer that is not what the library expects.
func (e *RedChamberError) Unwrap() error {
	return e.Err
}

// AuthenticationError says the API key is missing, invalid or expired (401).
type AuthenticationError struct {
	RedChamberError
}

// Unwrap gives the RedChamberError the error is.
func (e *AuthenticationError) Unwrap() error {
	return &e.RedChamberError
}

// RateLimitError says there were too many requests (429).
type RateLimitError struct {
	RedChamberError
}

// Unwrap gives the RedChamberError the error is.
func (e *RateLimitError) Unwrap() error {
	return &e.RedChamberError
}

// FieldError is one fault of a request the API could not read: the field it is about ("" when
// the API names none) and what is wrong with it.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError says the API could not read the request (422). Errors lists each fault.
type ValidationError struct {
	RedChamberError
	Errors []FieldError
}

// Unwrap gives the RedChamberError the error is.
func (e *ValidationError) Unwrap() error {
	return &e.RedChamberError
}
