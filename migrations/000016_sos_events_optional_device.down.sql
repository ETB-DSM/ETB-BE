-- device_id가 NULL인 SOS는 이전 스키마로 되돌릴 수 없으므로 삭제한다.
DELETE FROM sos_events WHERE device_id IS NULL;
ALTER TABLE sos_events DROP CONSTRAINT sos_events_device_id_fkey;
ALTER TABLE sos_events ADD CONSTRAINT sos_events_device_id_fkey
    FOREIGN KEY (device_id) REFERENCES devices(id) ON DELETE CASCADE;
ALTER TABLE sos_events ALTER COLUMN device_id SET NOT NULL;
