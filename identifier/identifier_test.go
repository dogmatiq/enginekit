package identifier_test

import (
	"errors"
	"strings"
	"testing"

	. "github.com/dogmatiq/enginekit/identifier"
)

func TestValidateInstanceID(t *testing.T) {
	cases := []struct {
		Name    string
		Input   string
		WantErr string
	}{
		{
			Name:  "ASCII",
			Input: "customer-123",
		},
		{
			Name:  "non-ASCII",
			Input: "名前😀",
		},
		{
			Name:  "starts with a digit",
			Input: "123",
		},
		{
			Name:  "contains whitespace",
			Input: "the id\n",
		},
		{
			Name:  "maximum length",
			Input: strings.Repeat("x", 1024),
		},
		{
			Name:    "empty",
			Input:   "",
			WantErr: `invalid instance ID (""), expected 1 to 1024 bytes of valid UTF-8 with no NUL characters`,
		},
		{
			Name:    "exceeds maximum length",
			Input:   strings.Repeat("x", 1025),
			WantErr: `invalid instance ID ("` + strings.Repeat("x", 64) + `"... (1025 bytes)), expected 1 to 1024 bytes of valid UTF-8 with no NUL characters`,
		},
		{
			Name:    "exceeds maximum length with multi-byte characters",
			Input:   strings.Repeat("é", 513),
			WantErr: `invalid instance ID ("` + strings.Repeat("é", 32) + `"... (1026 bytes)), expected 1 to 1024 bytes of valid UTF-8 with no NUL characters`,
		},
		{
			Name:    "invalid UTF-8",
			Input:   "id\xff",
			WantErr: `invalid instance ID ("id\xff"), expected 1 to 1024 bytes of valid UTF-8 with no NUL characters`,
		},
		{
			Name:    "contains NUL",
			Input:   "id\x00",
			WantErr: `invalid instance ID ("id\x00"), expected 1 to 1024 bytes of valid UTF-8 with no NUL characters`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			err := ValidateInstanceID(tc.Input)

			if tc.WantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}

			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			if got := err.Error(); got != tc.WantErr {
				t.Fatalf("unexpected error message:\n got: %s\nwant: %s", got, tc.WantErr)
			}

			var target InvalidInstanceIDError
			if !errors.As(err, &target) {
				t.Fatalf("expected an InvalidInstanceIDError, got %T", err)
			}

			if target.InvalidID != tc.Input {
				t.Fatalf("unexpected invalid ID: got %q, want %q", target.InvalidID, tc.Input)
			}
		})
	}
}

func TestValidateIdempotencyKey(t *testing.T) {
	cases := []struct {
		Name    string
		Input   string
		WantErr string
	}{
		{
			Name:  "ASCII",
			Input: "order-123/attempt-1",
		},
		{
			Name:  "maximum length",
			Input: strings.Repeat("x", 1024),
		},
		{
			Name:    "empty",
			Input:   "",
			WantErr: `invalid idempotency key (""), expected 1 to 1024 bytes of valid UTF-8 with no NUL characters`,
		},
		{
			Name:    "exceeds maximum length",
			Input:   strings.Repeat("x", 1025),
			WantErr: `invalid idempotency key ("` + strings.Repeat("x", 64) + `"... (1025 bytes)), expected 1 to 1024 bytes of valid UTF-8 with no NUL characters`,
		},
		{
			Name:    "invalid UTF-8",
			Input:   "key\xff",
			WantErr: `invalid idempotency key ("key\xff"), expected 1 to 1024 bytes of valid UTF-8 with no NUL characters`,
		},
		{
			Name:    "contains NUL",
			Input:   "key\x00",
			WantErr: `invalid idempotency key ("key\x00"), expected 1 to 1024 bytes of valid UTF-8 with no NUL characters`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			err := ValidateIdempotencyKey(tc.Input)

			if tc.WantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}

			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			if got := err.Error(); got != tc.WantErr {
				t.Fatalf("unexpected error message:\n got: %s\nwant: %s", got, tc.WantErr)
			}

			var target InvalidIdempotencyKeyError
			if !errors.As(err, &target) {
				t.Fatalf("expected an InvalidIdempotencyKeyError, got %T", err)
			}

			if target.InvalidKey != tc.Input {
				t.Fatalf("unexpected invalid key: got %q, want %q", target.InvalidKey, tc.Input)
			}
		})
	}
}
