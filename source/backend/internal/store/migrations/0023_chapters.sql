-- 训练路径：按 CSP/NOIP 考纲划分的章，章内挂讲解与练习
CREATE TABLE IF NOT EXISTS chapters (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    ordinal      INTEGER NOT NULL DEFAULT 0,
    grp          TEXT    NOT NULL DEFAULT '',
    title        TEXT    NOT NULL,
    summary      TEXT    NOT NULL DEFAULT '',
    content      TEXT    NOT NULL DEFAULT '',
    pass_percent INTEGER NOT NULL DEFAULT 60,
    enabled      INTEGER NOT NULL DEFAULT 1,
    created_at   TEXT    NOT NULL,
    updated_at   TEXT    NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_chapters_ordinal ON chapters(ordinal);

CREATE TABLE IF NOT EXISTS chapter_problems (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    chapter_id INTEGER NOT NULL REFERENCES chapters(id) ON DELETE CASCADE,
    problem_id INTEGER NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    ordinal    INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_chapter_problems_chapter ON chapter_problems(chapter_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_chapter_problem ON chapter_problems(chapter_id, problem_id);
