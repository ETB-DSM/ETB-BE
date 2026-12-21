-- 보호자 이메일 인증. 인증 코드를 입력해 확인된 이메일에만 SOS 위치 메일을 보낸다.
-- 기존 보호자는 인증 전이므로 false로 시작한다.
ALTER TABLE guardians ADD COLUMN email_verified BOOLEAN NOT NULL DEFAULT false;
