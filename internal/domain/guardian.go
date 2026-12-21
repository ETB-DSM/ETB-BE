package domain

import "strings"

// 보호자 알림은 이메일로만 보낸다(문자 기능 제거). 전화번호는 받지 않는다.
type CreateGuardianRequest struct {
	Name  string `json:"name"  binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

// UpdateGuardianRequest is a partial update. nil means unchanged.
// 이메일은 유일한 알림 수단이므로 삭제("")할 수 없다.
type UpdateGuardianRequest struct {
	Name  *string `json:"name"`
	Email *string `json:"email" binding:"omitempty,email"`
}

// Valid reports whether at least one field is set and none is blank.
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
	return true
}

type GuardianResponse struct {
	GuardianID string  `json:"guardianId"`
	Name       string  `json:"name"`
	// Deprecated: 전화번호는 더 이상 받지 않는다. 구버전 앱 호환을 위해 항상 ""로 내려준다.
	Phone      string  `json:"phone"`
	Email      *string `json:"email"`
}
