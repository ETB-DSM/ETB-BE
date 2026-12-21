package service

import (
	"fmt"
	"html"
	"strings"
)

// buildGuardianCodeMail renders the verification mail sent to a would-be guardian.
// The recipient is a third party, so it explains who is asking and what they agree to. Nickname is HTML-escaped.
func buildGuardianCodeMail(nickname, code string, expireMin int) (subject, body string) {
	if strings.TrimSpace(nickname) == "" {
		nickname = "사용자"
	}
	name := html.EscapeString(nickname)
	subject = "[AI-Cane] 보호자 등록 인증 코드"

	var b strings.Builder
	fmt.Fprintf(&b, "<p>%s님이 회원님을 AI-Cane 보호자로 등록하려고 합니다.</p>", name)
	fmt.Fprintf(&b, "<p>등록되면 %s님의 지팡이에서 SOS가 발생할 때 위치가 담긴 알림 메일을 받게 됩니다.</p>", name)
	fmt.Fprintf(&b, "<p>인증 코드: <strong>%s</strong> (%d분 이내 입력)</p>", html.EscapeString(code), expireMin)
	b.WriteString("<p>요청한 적이 없다면 이 메일을 무시하세요. 코드를 입력하지 않으면 등록되지 않습니다.</p>")
	return subject, b.String()
}
