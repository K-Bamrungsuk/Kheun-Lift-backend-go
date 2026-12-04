package service

import "testing"

func TestVerifyPassword(t *testing.T) {
	good := hashPassword("correct horse") // one slow hash, reused below

	tests := []struct {
		name    string
		pass    string
		encoded string
		want    bool
		wantErr bool
	}{
		{"same password", "correct horse", good, true, false},
		{"wrong password", "wrong", good, false, false},
		// Must not error: otherwise unknown-email logins return 500 instead of 401 and reveal which emails exist.
		{"dummy hash", "anything", dummyPasswordHash, false, false},
		{"not a hash", "x", "plain", false, true},
		{"bad base64 salt", "x", "$argon2id$v=19$m=65536,t=3,p=4$!!!!$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := verifyPassword(tt.pass, tt.encoded)
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Fatalf("got (%v, %v), want (%v, err=%v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
