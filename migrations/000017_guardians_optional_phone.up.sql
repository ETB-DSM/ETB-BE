-- 보호자 알림은 이메일만 쓴다(문자 기능 제거). 전화번호는 더 이상 받지 않는다.
-- 기존 데이터 보존을 위해 컬럼은 남기고 NULL만 허용한다.
ALTER TABLE guardians ALTER COLUMN phone DROP NOT NULL;
