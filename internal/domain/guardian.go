package domain

import "strings"

// 보호자 알림은 이메일로만 보낸다(문자 기능 제거). 전화번호는 받지 않는다.
// 이메일은 보호자 메일함으로 보낸 인증 코드(code)를 확인해야 등록된다.
type CreateGuardianRequest struct {
	Name  string `json:"name"  binding:"required"`
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code"  binding:"required,len=6,numeric"`
}

// UpdateGuardianRequest is a partial update. nil means unchanged.
// 이메일은 유일한 알림 수단이므로 삭제("")할 수 없다. 이메일을 보내면 그 주소로 받은 인증 코드도 함께 보내야 한다.
type UpdateGuardianRequest struct {
	Name  *string `json:"name"`
	Email *string `json:"email" binding:"omitempty,email"`
	Code  *string `json:"code"  binding:"omitempty,len=6,numeric"`
}

// Valid reports whether at least one field is set, none is blank, and an email change carries a code.
// validator's omitempty also skips pointers to "", so blank checks live here instead of binding tags.
func (r UpdateGuardianRequest) Valid() bool {
	if r.Name == nil && r.Email == nil {
		return false
	}
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return false
	}
	if r.Email != nil && strings.TrimSpace(*r.Email) == "" {
		return false
	}
	if r.Email != nil && (r.Code == nil || *r.Code == "") {
		return false
	}
	return true
}

// SendGuardianCodeRequest asks the server to email a verification code to a guardian's address.
type SendGuardianCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type SendGuardianCodeResponse struct {
	Message        string `json:"message"`
	ExpiresInSec   int    `json:"expiresInSec"`
	ResendAfterSec int    `json:"resendAfterSec"`
}

type GuardianResponse struct {
	GuardianID string `json:"guardianId"`
	Name       string `json:"name"`
	// Deprecated: 전화번호는 더 이상 받지 않는다. 구버전 앱 호환을 위해 항상 ""로 내려준다.
	Phone         string  `json:"phone"`
	Email         *string `json:"email"`
	EmailVerified bool    `json:"emailVerified"`
}

// NormalizeEmail trims spaces and lowercases, so the same address compares equal however it was typed.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
