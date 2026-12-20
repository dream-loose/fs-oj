-- 公开 Rated 赛审核：团队赛 → 提交工单 → 管理员审核 → 转公开赛（可选计入 rating）
ALTER TABLE contests ADD COLUMN host_team TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS contest_requests (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    contest_id    INTEGER NOT NULL,
    team_id       INTEGER NOT NULL,
    team_name     TEXT    NOT NULL DEFAULT '',
    applicant_id  INTEGER NOT NULL,
    applicant_name TEXT   NOT NULL DEFAULT '',
    note          TEXT    NOT NULL DEFAULT '',
    div           INTEGER NOT NULL DEFAULT 3,
    problem_count INTEGER NOT NULL DEFAULT 0,
    status        TEXT    NOT NULL DEFAULT 'pending',   -- pending / approved / rejected
    reviewer_id   INTEGER NOT NULL DEFAULT 0,
    reviewer_name TEXT    NOT NULL DEFAULT '',
    review_note   TEXT    NOT NULL DEFAULT '',
    created_at    TEXT    NOT NULL,
    reviewed_at   TEXT    NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_contest_req_status ON contest_requests(status, id);
CREATE INDEX IF NOT EXISTS idx_contest_req_contest ON contest_requests(contest_id, id);
