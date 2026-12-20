-- 0013_super_and_credit.sql
-- 咕值（信用分）+ 超级账号

-- 超级账号：唯一，能设置/取消管理员。普通 admin 不能动别人的角色。
ALTER TABLE users ADD COLUMN is_super INTEGER NOT NULL DEFAULT 0;
UPDATE users SET is_super = 1 WHERE username = 'admin' AND role = 'admin';

-- 咕值流水：当前分 = 起始值 + 该类别全部 delta，再夹到 0..100
CREATE TABLE IF NOT EXISTS credit_events (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id     INTEGER NOT NULL,
    category    TEXT    NOT NULL,               -- base | practice | community | contest | achievement
    delta       INTEGER NOT NULL,
    reason      TEXT    NOT NULL DEFAULT '',
    ref_type    TEXT    NOT NULL DEFAULT '',    -- solution / report / contest / manual ...
    ref_id      INTEGER NOT NULL DEFAULT 0,
    operator_id INTEGER NOT NULL DEFAULT 0,     -- 0 表示系统自动
    created_at  TEXT    NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_credit_user ON credit_events(user_id, category);
CREATE INDEX IF NOT EXISTS idx_credit_ref ON credit_events(ref_type, ref_id);
