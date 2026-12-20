-- 通用工单：举报违规（辱骂/抄袭/作弊）、申诉、建议与申请
CREATE TABLE IF NOT EXISTS tickets (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    kind         TEXT NOT NULL DEFAULT 'report',   -- report 举报 / appeal 申诉 / suggestion 建议申请
    category     TEXT NOT NULL DEFAULT 'other',
    title        TEXT NOT NULL,
    content      TEXT NOT NULL,
    reporter_id  INTEGER NOT NULL,
    reporter_name TEXT NOT NULL DEFAULT '',
    target_type  TEXT NOT NULL DEFAULT '',         -- user / problem / submission / contest / ''
    target_id    INTEGER NOT NULL DEFAULT 0,
    target_label TEXT NOT NULL DEFAULT '',
    status       TEXT NOT NULL DEFAULT 'pending',  -- pending / processing / resolved / rejected
    handler_id   INTEGER NOT NULL DEFAULT 0,
    handler_name TEXT NOT NULL DEFAULT '',
    reply        TEXT NOT NULL DEFAULT '',
    credit_action TEXT NOT NULL DEFAULT '',        -- '' / base50 / practice_zero / contest_zero
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL,
    handled_at   TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_tickets_status ON tickets(status, id);
CREATE INDEX IF NOT EXISTS idx_tickets_reporter ON tickets(reporter_id, id);
