package identifier

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// MaxLength is the maximum length of an aggregate or process instance ID, or
// an idempotency key, in bytes.
const MaxLength = 1024

// ValidateInstanceID returns an error if id isn't a valid aggregate or process
// instance ID.
//
// A valid instance ID is between 1 and [MaxLength] bytes of valid UTF-8, and
// doesn't contain the NUL character (U+0000).
//
// See ADR-39 in the Dogma repository.
func ValidateInstanceID(id string) error {
	if !isValid(id) {
		return InvalidInstanceIDError{id}
	}
	return nil
}

// ValidateIdempotencyKey returns an error if key isn't a valid idempotency key.
//
// A valid idempotency key is between 1 and [MaxLength] bytes of valid UTF-8,
// and doesn't contain the NUL character (U+0000).
//
// See ADR-39 in the Dogma repository.
func ValidateIdempotencyKey(key string) error {
	if !isValid(key) {
		return InvalidIdempotencyKeyError{key}
	}
	return nil
}

// InvalidInstanceIDError indicates that an aggregate or process instance ID
// is invalid.
type InvalidInstanceIDError struct {
	InvalidID string
}

func (e InvalidInstanceIDError) Error() string {
	return fmt.Sprintf(
		"invalid instance ID (%s), expected 1 to %d bytes of valid UTF-8 with no NUL characters",
		quote(e.InvalidID),
		MaxLength,
	)
}

// InvalidIdempotencyKeyError indicates that an idempotency key is invalid.
type InvalidIdempotencyKeyError struct {
	InvalidKey string
}

func (e InvalidIdempotencyKeyError) Error() string {
	return fmt.Sprintf(
		"invalid idempotency key (%s), expected 1 to %d bytes of valid UTF-8 with no NUL characters",
		quote(e.InvalidKey),
		MaxLength,
	)
}

func isValid(id string) bool {
	return len(id) > 0 &&
		len(id) <= MaxLength &&
		utf8.ValidString(id) &&
		!strings.ContainsRune(id, 0)
}

// maxQuotedLength is the number of bytes of an invalid ID that are included in
// an error message.
const maxQuotedLength = 64

// quote returns a quoted representation of id for use in an error message,
// truncating it if it's longer than [maxQuotedLength] bytes.
func quote(id string) string {
	if len(id) <= maxQuotedLength {
		return fmt.Sprintf("%q", id)
	}
	return fmt.Sprintf("%q... (%d bytes)", id[:maxQuotedLength], len(id))
}
