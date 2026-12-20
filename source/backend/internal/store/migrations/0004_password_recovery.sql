-- 0004_password_recovery.sql
-- 自助找回密码：安全问题 + 一次性重置码（管理员只发码，密码始终由用户自己设置）

ALTER TABLE users ADD COLUMN security_question TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN security_answer  TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS password_resets (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL,
    code_hash  TEXT    NOT NULL,                     -- sha256(username + ':' + code)
    kind       TEXT    NOT NULL DEFAULT 'admin',     -- admin（管理员发放）| question（答对安全问题后签发）
    expires_at TEXT    NOT NULL,
    used       INTEGER NOT NULL DEFAULT 0,
    created_at TEXT    NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_password_resets_user ON password_resets(user_id, used, id DESC);
