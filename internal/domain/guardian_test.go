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
		{"email removal not allowed", UpdateGuardianRequest{Email: ptr(""), Code: ptr("123456")}, false},
		{"whitespace email", UpdateGuardianRequest{Email: ptr("  "), Code: ptr("123456")}, false},
		{"email without code", UpdateGuardianRequest{Email: ptr("a@b.com")}, false},
		{"email with blank code", UpdateGuardianRequest{Email: ptr("a@b.com"), Code: ptr("")}, false},
		{"email with code", UpdateGuardianRequest{Email: ptr("a@b.com"), Code: ptr("123456")}, true},
		{"code only", UpdateGuardianRequest{Code: ptr("123456")}, false},
		{"name only", UpdateGuardianRequest{Name: ptr("홍길동")}, true},
		{"name and email with code", UpdateGuardianRequest{Name: ptr("홍길동"), Email: ptr("a@b.com"), Code: ptr("123456")}, true},
		{"valid email with blank name", UpdateGuardianRequest{Name: ptr(""), Email: ptr("a@b.com"), Code: ptr("123456")}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.req.Valid(); got != tt.want {
				t.Errorf("Valid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNormalizeEmail(t *testing.T) {
	tests := []struct{ in, want string }{
		{"a@b.com", "a@b.com"},
		{"  A@B.Com ", "a@b.com"},
		{"User.Name@Gmail.COM", "user.name@gmail.com"},
	}
	for _, tt := range tests {
		if got := NormalizeEmail(tt.in); got != tt.want {
			t.Errorf("NormalizeEmail(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
