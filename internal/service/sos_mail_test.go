package service

import (
	"strings"
	"testing"
	"time"
)

func baseMail() sosMail {
	return sosMail{
		GuardianName: "보호자",
		UserNickname: "사용자",
		DeviceName:   "지팡이",
		EventType:    "fall",
		Latitude:     37.5665,
		Longitude:    126.978,
		OccurredAt:   time.Date(2026, 12, 17, 3, 4, 0, 0, time.UTC),
	}
}

func TestBuildSosMailEventLabels(t *testing.T) {
	cases := map[string]string{
		"fall":             "넘어짐이 확인되었습니다",
		"fall_detected":    "20초 동안 응답이 없었습니다",
		"manual_sos":       "SOS를 요청했습니다",
		"emergency_button": "비상 버튼을 눌렀습니다",
		"unknown":          "SOS가 발생했습니다",
	}
	for eventType, want := range cases {
		m := baseMail()
		m.EventType = eventType
		if _, body := buildSosMail(m); !strings.Contains(body, want) {
			t.Errorf("%s: body missing %q", eventType, want)
		}
	}
}

func TestBuildSosMailLocationAndTime(t *testing.T) {
	_, body := buildSosMail(baseMail())
	for _, want := range []string{
		"https://maps.google.com/?q=37.566500,126.978000",
		"https://map.kakao.com/link/map/SOS%20%EC%9C%84%EC%B9%98,37.566500,126.978000",
		"2026-12-17 12:04 (KST)",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestBuildSosMailEscapesUserInput(t *testing.T) {
	m := baseMail()
	m.UserNickname = "<b>x</b>"
	m.DeviceName = "<script>"
	m.GuardianName = "a&b"
	subject, body := buildSosMail(m)
	if strings.Contains(body, "<b>x</b>") || strings.Contains(body, "<script>") {
		t.Errorf("body not escaped: %s", body)
	}
	if !strings.Contains(body, "&lt;b&gt;x&lt;/b&gt;") || !strings.Contains(body, "a&amp;b") {
		t.Errorf("escaped text missing: %s", body)
	}
	if !strings.Contains(subject, "<b>x</b>") {
		t.Errorf("subject should keep plain text: %s", subject)
	}
}

func TestBuildSosMailSubjectSanitized(t *testing.T) {
	m := baseMail()
	m.UserNickname = "a\r\nBcc: x@y.com" + strings.Repeat("가", 40)
	subject, _ := buildSosMail(m)
	if strings.ContainsAny(subject, "\r\n") {
		t.Errorf("subject has control chars: %q", subject)
	}
	if !strings.Contains(subject, "…") {
		t.Errorf("long nickname should be truncated: %q", subject)
	}
}

func TestBuildSosMailBattery(t *testing.T) {
	_, body := buildSosMail(baseMail())
	if strings.Contains(body, "배터리") {
		t.Error("battery line should be omitted when nil")
	}
	m := baseMail()
	b := int32(42)
	m.Battery = &b
	if _, body := buildSosMail(m); !strings.Contains(body, "지팡이 배터리: 42%") {
		t.Error("battery line missing")
	}
}

func TestBuildSosMailDeviceName(t *testing.T) {
	m := baseMail()
	m.DeviceName = "내 지팡이"
	if _, body := buildSosMail(m); !strings.Contains(body, "사용자님의 지팡이(내 지팡이)에서") {
		t.Fatalf("named device: %s", body)
	}

	m.DeviceName = ""
	_, body := buildSosMail(m)
	if !strings.Contains(body, "사용자님의 지팡이에서") || strings.Contains(body, "지팡이()") {
		t.Fatalf("no device: %s", body)
	}
}
