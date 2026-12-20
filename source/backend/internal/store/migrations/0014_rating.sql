-- 0014_rating.sql
-- 比赛等级分（rating）：只有「计入 rating」的比赛在结束后结算

ALTER TABLE contests ADD COLUMN rated    INTEGER NOT NULL DEFAULT 0;
ALTER TABLE contests ADD COLUMN rated_at TEXT    NOT NULL DEFAULT '';
ALTER TABLE users    ADD COLUMN max_rating INTEGER NOT NULL DEFAULT 0;

-- 起点统一成 Elo 中性值 1500（以前 rating 只是占位用的 1000）
UPDATE users SET rating = 1500 WHERE rating = 1000;
UPDATE users SET max_rating = rating WHERE max_rating = 0;

CREATE TABLE IF NOT EXISTS rating_history (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id     INTEGER NOT NULL,
    contest_id  INTEGER NOT NULL,
    contest_title TEXT  NOT NULL DEFAULT '',
    rank        INTEGER NOT NULL DEFAULT 0,   -- 本场名次
    total       INTEGER NOT NULL DEFAULT 0,   -- 本场人数
    old_rating  INTEGER NOT NULL DEFAULT 0,
    new_rating  INTEGER NOT NULL DEFAULT 0,
    delta       INTEGER NOT NULL DEFAULT 0,
    performance INTEGER NOT NULL DEFAULT 0,   -- 本场表现分
    created_at  TEXT    NOT NULL,
    UNIQUE(user_id, contest_id)
);
CREATE INDEX IF NOT EXISTS idx_rating_user ON rating_history(user_id, id);
