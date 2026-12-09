package auth

import "testing"

func TestVerifyPassword(t *testing.T) {
	good := hashPassword("correct horse") // one slow hash, reused below

	tests := []struct {
		name     string
		password string
		encoded  string
		want     bool
		wantErr  bool
	}{
		{"same password", "correct horse", good, true, false},
		{"wrong password", "wrong", good, false, false},
		// Must not error: otherwise unknown-email logins return 500 instead of 401 and reveal which emails exist.
		{"dummy hash", "anything", dummyPasswordHash, false, false},
		{"not a hash", "x", "plain", false, true},
		{"bad base64 salt", "x", "$argon2id$v=19$m=65536,t=3,p=4$!!!!$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", false, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := verifyPassword(test.password, test.encoded)
			if got != test.want || (err != nil) != test.wantErr {
				t.Fatalf("got (%v, %v), want (%v, err=%v)", got, err, test.want, test.wantErr)
			}
		})
	}
}
