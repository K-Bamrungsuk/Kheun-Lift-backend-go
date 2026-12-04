package handler

import (
	"strings"
	"testing"
)

func TestDecodeUpdateUser(t *testing.T) {
	t.Run("absent fields stay unchanged", func(t *testing.T) {
		in, err := decodeUpdateUser(strings.NewReader(`{"username":"bob"}`))
		if err != nil || in.Username == nil || *in.Username != "bob" ||
			in.Height != nil || in.ClearHeight || in.ClearDateOfBirth || in.DateOfBirth != nil {
			t.Fatalf("got %+v, err %v", in, err)
		}
	})
	t.Run("null clears height and dateOfBirth", func(t *testing.T) {
		in, err := decodeUpdateUser(strings.NewReader(`{"height":null,"dateOfBirth":null}`))
		if err != nil || !in.ClearHeight || !in.ClearDateOfBirth || in.Height != nil || in.DateOfBirth != nil {
			t.Fatalf("got %+v, err %v", in, err)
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
