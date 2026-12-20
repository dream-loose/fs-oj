-- 0005_training.sql
-- 训练题单：从「前端按标签硬编码聚合」改为数据库表，可在后台增删题目与排序

CREATE TABLE IF NOT EXISTS training_lists (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    slug       TEXT    NOT NULL UNIQUE,
    title      TEXT    NOT NULL,
    intro      TEXT    NOT NULL DEFAULT '',
    accent     TEXT    NOT NULL DEFAULT '#0f8a58',
    sort       INTEGER NOT NULL DEFAULT 0,
    is_public  INTEGER NOT NULL DEFAULT 1,
    created_at TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS training_items (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    list_id    INTEGER NOT NULL REFERENCES training_lists(id) ON DELETE CASCADE,
    problem_id INTEGER NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    idx        INTEGER NOT NULL DEFAULT 0,
    note       TEXT    NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_training_items_list ON training_items(list_id, idx);
CREATE INDEX IF NOT EXISTS idx_training_items_problem ON training_items(problem_id);
