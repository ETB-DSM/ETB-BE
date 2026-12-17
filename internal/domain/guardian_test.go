package domain

import "testing"

func ptr(s string) *string { return &s }

func TestUpdateGuardianRequestValid(t *testing.T) {
	tests := []struct {
		name string
		req  UpdateGuardianRequest
		want bool
	}{
		{"empty request", UpdateGuardianRequest{}, false},
		{"blank name", UpdateGuardianRequest{Name: ptr("")}, false},
		{"whitespace phone", UpdateGuardianRequest{Phone: ptr("  ")}, false},
		{"email removal only", UpdateGuardianRequest{Email: ptr("")}, true},
		{"email only", UpdateGuardianRequest{Email: ptr("a@b.com")}, true},
		{"name and phone", UpdateGuardianRequest{Name: ptr("홍길동"), Phone: ptr("010-0000-0000")}, true},
		{"valid email with blank name", UpdateGuardianRequest{Name: ptr(""), Email: ptr("a@b.com")}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.req.Valid(); got != tt.want {
				t.Errorf("Valid() = %v, want %v", got, tt.want)
			}
		})
	}
}
