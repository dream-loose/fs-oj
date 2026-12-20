-- 0002_favorites_announcements.sql
-- 收藏题目 + 站内公告（首页右栏由死数据改为读库，后台可维护）

CREATE TABLE IF NOT EXISTS favorites (
    user_id    INTEGER NOT NULL,
    problem_id INTEGER NOT NULL,
    created_at TEXT    NOT NULL,
    PRIMARY KEY (user_id, problem_id),
    FOREIGN KEY (user_id)    REFERENCES users(id)    ON DELETE CASCADE,
    FOREIGN KEY (problem_id) REFERENCES problems(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_favorites_user ON favorites(user_id, created_at);

CREATE TABLE IF NOT EXISTS announcements (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    title      TEXT    NOT NULL,
    content    TEXT    NOT NULL DEFAULT '',
    level      TEXT    NOT NULL DEFAULT 'info',   -- info | tip | warn
    is_pinned  INTEGER NOT NULL DEFAULT 0,
    is_visible INTEGER NOT NULL DEFAULT 1,
    author_id  INTEGER,
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_announcements_visible ON announcements(is_visible, is_pinned);
