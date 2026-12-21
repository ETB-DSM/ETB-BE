package service

import (
	"fmt"
	"html"
	"net/url"
	"strings"
	"time"
	"unicode"
)

const maxSubjectNameRunes = 30

// subjectName strips control characters (e.g. CR/LF) and limits length for use in a mail subject.
func subjectName(s string) string {
	r := []rune(strings.Map(func(c rune) rune {
		if unicode.IsControl(c) {
			return -1
		}
		return c
	}, s))
	if len(r) > maxSubjectNameRunes {
		return string(r[:maxSubjectNameRunes]) + "…"
	}
	return string(r)
}

var kst = time.FixedZone("KST", 9*60*60)

type sosMail struct {
	GuardianName string
	UserNickname string
	DeviceName   string
	EventType    string
	Latitude     float64
	Longitude    float64
	Battery      *int32
	OccurredAt   time.Time
}

func sosEventLabel(eventType string) string {
	switch eventType {
	case "fall":
		return "넘어짐이 확인되었습니다"
	case "fall_detected":
		return "넘어짐이 감지되었고, 20초 동안 응답이 없었습니다"
	case "manual_sos":
		return "SOS를 요청했습니다"
	case "emergency_button":
		return "비상 버튼을 눌렀습니다"
	default:
		return "SOS가 발생했습니다"
	}
}

// buildSosMail builds the guardian notification subject and HTML body.
// User-supplied text (nickname, device name, guardian name) is HTML-escaped.
func buildSosMail(m sosMail) (subject, body string) {
	nickname := html.EscapeString(m.UserNickname)
	subject = fmt.Sprintf("[AI-Cane] %s님에게 도움이 필요할 수 있습니다", subjectName(m.UserNickname))

	coords := fmt.Sprintf("%.6f,%.6f", m.Latitude, m.Longitude)
	kakao := "https://map.kakao.com/link/map/" + url.PathEscape("SOS 위치") + "," + coords
	google := "https://maps.google.com/?q=" + coords

	var b strings.Builder
	fmt.Fprintf(&b, "<p>%s님, 안녕하세요.</p>", html.EscapeString(m.GuardianName))
	// 기기 없이 기록된 SOS(BLE 전용 지팡이)는 기기 이름을 붙이지 않는다.
	cane := "지팡이"
	if m.DeviceName != "" {
		cane = fmt.Sprintf("지팡이(%s)", html.EscapeString(m.DeviceName))
	}
	fmt.Fprintf(&b, "<p><strong>%s님의 %s에서 %s.</strong></p>", nickname, cane, sosEventLabel(m.EventType))
	b.WriteString("<ul>")
	fmt.Fprintf(&b, "<li>발생 시각: %s (KST)</li>", m.OccurredAt.In(kst).Format("2006-01-02 15:04"))
	fmt.Fprintf(&b, `<li>위치: <a href="%s">카카오맵</a> · <a href="%s">구글 지도</a></li>`, kakao, google)
	if m.Battery != nil {
		fmt.Fprintf(&b, "<li>지팡이 배터리: %d%%</li>", *m.Battery)
	}
	b.WriteString("</ul>")
	b.WriteString("<p>자동 발송된 메일입니다. 먼저 전화로 연락해 보세요.</p>")
	return subject, b.String()
}
