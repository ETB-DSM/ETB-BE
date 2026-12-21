package service

import (
	"strings"
	"testing"
)

func TestBuildGuardianCodeMail(t *testing.T) {
	subject, body := buildGuardianCodeMail("민수", "012345", 5)
	if subject != "[AI-Cane] 보호자 등록 인증 코드" {
		t.Errorf("subject = %q", subject)
	}
	for _, want := range []string{"민수님이 회원님을 AI-Cane 보호자로 등록하려고", "<strong>012345</strong>", "5분 이내", "무시하세요"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q: %s", want, body)
		}
	}
}

func TestBuildGuardianCodeMailEscapesNickname(t *testing.T) {
	_, body := buildGuardianCodeMail(`<script>alert(1)</script>`, "123456", 5)
	if strings.Contains(body, "<script>") {
		t.Errorf("nickname not escaped: %s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Errorf("escaped nickname missing: %s", body)
	}
}

func TestBuildGuardianCodeMailBlankNickname(t *testing.T) {
	_, body := buildGuardianCodeMail("  ", "123456", 5)
	if !strings.Contains(body, "사용자님이 회원님을") {
		t.Errorf("blank nickname fallback missing: %s", body)
	}
}
