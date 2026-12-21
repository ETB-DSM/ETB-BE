-- 지팡이는 BLE로 휴대폰과만 통신하므로 SOS는 서버 기기 없이도 기록한다.
ALTER TABLE sos_events ALTER COLUMN device_id DROP NOT NULL;
-- 기기를 삭제해도 SOS 이력은 남긴다.
ALTER TABLE sos_events DROP CONSTRAINT sos_events_device_id_fkey;
ALTER TABLE sos_events ADD CONSTRAINT sos_events_device_id_fkey
    FOREIGN KEY (device_id) REFERENCES devices(id) ON DELETE SET NULL;
