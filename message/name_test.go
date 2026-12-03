package message_test

import (
	"testing"

	. "github.com/dogmatiq/enginekit/enginetest/stubs"
	. "github.com/dogmatiq/enginekit/message"
)

func TestNameFor(t *testing.T) {
	got := NameFor[*CommandStub[TypeA]]()
	want := Name("*github.com/dogmatiq/enginekit/enginetest/stubs.CommandStub[github.com/dogmatiq/enginekit/enginetest/stubs.TypeA]")

	if got != want {
		t.Fatalf("unexpected name: got %q, want %q", got, want)
	}
}

func TestNameOf(t *testing.T) {
	got := NameOf(CommandA1)
	want := NameFor[*CommandStub[TypeA]]()

	if got != want {
		t.Fatalf("unexpected name: got %q, want %q", got, want)
	}
}

func TestName_unqualified(t *testing.T) {
	cases := []struct {
		Name  string
		Input Name
		Want  string
	}{
		{
			Name:  "type",
			Input: "github.com/example/shop.OrderPlaced",
			Want:  "OrderPlaced",
		},
		{
			Name:  "pointer type",
			Input: "*github.com/example/shop.OrderPlaced",
			Want:  "OrderPlaced",
		},
		{
			Name:  "generic type",
			Input: NameFor[*CommandStub[TypeA]](),
			Want:  "CommandStub[TypeA]",
		},
		{
			Name:  "generic type with a type argument from another package",
			Input: "*github.com/example/foo.Blah[*github.com/example/spam.X]",
			Want:  "Blah[X]",
		},
	}

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			got := c.Input.Unqualified()

			if got != c.Want {
				t.Fatalf("unexpected unqualified name: got %q, want %q", got, c.Want)
			}
		})
	}
}
