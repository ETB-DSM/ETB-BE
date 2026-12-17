package domain

import "strings"

type CreateGuardianRequest struct {
	Name  string `json:"name"  binding:"required"`
	Phone string `json:"phone" binding:"required"`
	Email string `json:"email" binding:"omitempty,email"`
}

// UpdateGuardianRequest is a partial update. nil means unchanged; Email "" removes the email.
type UpdateGuardianRequest struct {
	Name  *string `json:"name"`
	Phone *string `json:"phone"`
	Email *string `json:"email" binding:"omitempty,email"`
}

// Valid reports whether at least one field is set and name/phone, when set, are not blank.
// validator's omitempty also skips pointers to "", so blank checks live here instead of binding tags.
func (r UpdateGuardianRequest) Valid() bool {
	if r.Name == nil && r.Phone == nil && r.Email == nil {
		return false
	}
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return false
	}
	if r.Phone != nil && strings.TrimSpace(*r.Phone) == "" {
		return false
	}
	return true
}

type GuardianResponse struct {
	GuardianID string  `json:"guardianId"`
	Name       string  `json:"name"`
	Phone      string  `json:"phone"`
	Email      *string `json:"email"`
}
