package config

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dogmatiq/enginekit/optional"
)

// Identity is a [Component] that that represents the unique identity of an
// [Entity].
type Identity struct {
	ComponentCommon

	// Name is the name element of the identity.
	Name optional.Optional[string]

	// Key is the key element of the identity.
	Key optional.Optional[UnparsedUUID]
}

func (i *Identity) String() string {
	var w strings.Builder

	w.WriteString("identity")

	name, nameOK := i.Name.TryGet()
	key, keyOK := i.Key.TryGet()

	if !nameOK && !keyOK {
		return w.String()
	}

	w.WriteByte(':')

	if !nameOK {
		w.WriteByte('?')
	} else if !isPrintable(name) || strings.Contains(name, `"`) {
		w.WriteString(strconv.Quote(name))
	} else {
		w.WriteString(name)
	}

	w.WriteByte('/')

	if !keyOK {
		w.WriteByte('?')
	} else if id, ok := key.TryAsStd(); ok {
		w.WriteString(id.String())
	} else if !isPrintable(key.String()) || strings.Contains(key.String(), `"`) {
		w.WriteString(strconv.Quote(key.String()))
	} else {
		w.WriteString(key.String())
	}

	return w.String()
}

func (i *Identity) validate(ctx *validateContext) {
	validateComponent(ctx)

	if n, ok := i.Name.TryGet(); ok {
		if !isValidIdentityName(n) {
			ctx.Invalid(InvalidIdentityNameError{n})
		}
	} else {
		ctx.Absent("name")
	}

	if k, ok := i.Key.TryGet(); ok {
		if _, ok := k.TryAsStd(); !ok {
			ctx.Invalid(InvalidIdentityKeyError{k.String()})
		}
	} else {
		ctx.Absent("key")
	}
}

func (i *Identity) describe(ctx *describeContext) {
	ctx.DescribeFidelity()
	ctx.Print("identity")

	n, hasN := i.Name.TryGet()
	k, hasK := i.Key.TryGet()

	if hasN || hasK {
		ctx.Print(" ")

		if !hasN {
			ctx.Print("?")
		} else if !isPrintable(n) || strings.Contains(n, `"`) {
			ctx.Print(strconv.Quote(n))
		} else {
			ctx.Print(n)
		}

		ctx.Print("/")

		if !hasK {
			ctx.Print("?")
		} else if !isPrintable(k.String()) || strings.Contains(k.String(), `"`) {
			ctx.Print(strconv.Quote(k.String()))
		} else {
			ctx.Print(k.String())

			if id, ok := k.TryAsStd(); ok {
				if id.String() != k.String() {
					ctx.Print(" (non-canonical)")
				}
			}
		}
	}

	ctx.Print("\n")
	ctx.DescribeErrors()
}

// InvalidIdentityNameError indicates that the "name" element of an [Identity]
// is invalid.
type InvalidIdentityNameError struct {
	InvalidName string
}

func (e InvalidIdentityNameError) Error() string {
	return fmt.Sprintf("invalid name (%q), expected a printable UTF-8 string of 1 to 255 bytes, starting with a letter and with no whitespace", e.InvalidName)
}

// InvalidIdentityKeyError indicates that the "key" element of an [Identity]
// is invalid.
type InvalidIdentityKeyError struct {
	InvalidKey string
}

func (e InvalidIdentityKeyError) Error() string {
	return fmt.Sprintf("invalid key (%q), expected an RFC 4122/9562 UUID", e.InvalidKey)
}

// maxIdentityNameLength is the maximum length of an identity name, in bytes.
const maxIdentityNameLength = 255

// isValidIdentityName returns true if n meets Dogma's constraints on identity
// names.
//
// A valid name is between 1 and 255 bytes of valid UTF-8, contains only
// non-whitespace printable characters, and starts with a letter, as defined
// by [unicode.IsLetter].
//
// See ADR-20 and ADR-40 in the Dogma repository.
func isValidIdentityName(n string) bool {
	if len(n) > maxIdentityNameLength || !isPrintable(n) {
		return false
	}

	r, _ := utf8.DecodeRuneInString(n)
	return unicode.IsLetter(r)
}

// isPrintable returns true if n is a non-empty string containing only
// non-whitespace printable Unicode characters, encoded as valid UTF-8.
func isPrintable(n string) bool {
	if len(n) == 0 || !utf8.ValidString(n) {
		return false
	}

	for _, r := range n {
		if unicode.IsSpace(r) || !unicode.IsPrint(r) {
			return false
		}
	}

	return true
}
