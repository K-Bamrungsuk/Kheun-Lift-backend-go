package user

import (
	"strings"
	"testing"
)

func TestDecodeUpdateUser(t *testing.T) {
	t.Run("absent fields stay unchanged", func(t *testing.T) {
		input, err := decodeUpdateUser(strings.NewReader(`{"username":"bob"}`))
		if err != nil || input.Username == nil || *input.Username != "bob" ||
			input.Height != nil || input.ClearHeight || input.ClearDateOfBirth || input.DateOfBirth != nil {
			t.Fatalf("got %+v, err %v", input, err)
		}
	})
	t.Run("null clears height and dateOfBirth", func(t *testing.T) {
		input, err := decodeUpdateUser(strings.NewReader(`{"height":null,"dateOfBirth":null}`))
		if err != nil || !input.ClearHeight || !input.ClearDateOfBirth || input.Height != nil || input.DateOfBirth != nil {
			t.Fatalf("got %+v, err %v", input, err)
		}
	})
	for name, body := range map[string]string{
		"null on username": `{"username":null}`,
		"unknown field":    `{"role":"admin"}`,
	} {
		t.Run("rejects "+name, func(t *testing.T) {
			if _, err := decodeUpdateUser(strings.NewReader(body)); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
