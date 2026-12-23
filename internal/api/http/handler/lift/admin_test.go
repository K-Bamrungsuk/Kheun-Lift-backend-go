package lift

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReviewInputError(t *testing.T) {
	text := func(value string) *string { return &value }
	tests := []struct {
		name       string
		input      UpdateLiftStatusRequest
		wantErr    bool
		wantReason *string
	}{
		{name: "verified ok", input: UpdateLiftStatusRequest{Status: "verified"}},
		{name: "verified with category", input: UpdateLiftStatusRequest{Status: "verified", Category: text("lockout")}, wantErr: true},
		{name: "verified with reason", input: UpdateLiftStatusRequest{Status: "verified", Reason: text("x")}, wantErr: true},
		{name: "rejected without category", input: UpdateLiftStatusRequest{Status: "rejected"}, wantErr: true},
		{name: "rejected unknown category", input: UpdateLiftStatusRequest{Status: "rejected", Category: text("bad")}, wantErr: true},
		{name: "other without reason", input: UpdateLiftStatusRequest{Status: "rejected", Category: text("other")}, wantErr: true},
		{name: "other with blank reason", input: UpdateLiftStatusRequest{Status: "rejected", Category: text("other"), Reason: text("   ")}, wantErr: true},
		{name: "lockout without reason", input: UpdateLiftStatusRequest{Status: "rejected", Category: text("lockout")}},
		{name: "lockout trims reason", input: UpdateLiftStatusRequest{Status: "rejected", Category: text("lockout"), Reason: text("  left knee  ")}, wantReason: text("left knee")},
		{name: "reason 300 runes", input: UpdateLiftStatusRequest{Status: "rejected", Category: text("lockout"), Reason: text(strings.Repeat("ก", 300))}},
		{name: "reason 301 runes", input: UpdateLiftStatusRequest{Status: "rejected", Category: text("lockout"), Reason: text(strings.Repeat("ก", 301))}, wantErr: true},
		{name: "unknown status", input: UpdateLiftStatusRequest{Status: "pending"}, wantErr: true},
		{name: "revoked without category", input: UpdateLiftStatusRequest{Status: "revoked"}, wantErr: true},
		{name: "revoked unknown category", input: UpdateLiftStatusRequest{Status: "revoked", Category: text("bad")}, wantErr: true},
		{name: "revoked other with blank reason", input: UpdateLiftStatusRequest{Status: "revoked", Category: text("other"), Reason: text("   ")}, wantErr: true},
		{name: "revoked trims reason", input: UpdateLiftStatusRequest{Status: "revoked", Category: text("lockout"), Reason: text("  left knee  ")}, wantReason: text("left knee")},
		{name: "revoked reason 301 runes", input: UpdateLiftStatusRequest{Status: "revoked", Category: text("lockout"), Reason: text(strings.Repeat("ก", 301))}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			message := reviewInputError(&test.input)
			assert.Equal(t, test.wantErr, message != "")
			if test.wantReason != nil {
				assert.Equal(t, *test.wantReason, *test.input.Reason)
			}
		})
	}
}
