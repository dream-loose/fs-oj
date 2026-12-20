-- 0001_init.sql 初始表结构（SQLite）
-- 时间统一存 TEXT，格式 2006-01-02T15:04:05.000Z（UTC 毫秒），可直接字典序排序

CREATE TABLE IF NOT EXISTS users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT    NOT NULL UNIQUE,
    password_hash TEXT    NOT NULL,
    nickname      TEXT    NOT NULL DEFAULT '',
    email         TEXT    NOT NULL DEFAULT '',
    avatar_url    TEXT    NOT NULL DEFAULT '',
    bio           TEXT    NOT NULL DEFAULT '',
    role          TEXT    NOT NULL DEFAULT 'user',      -- user | admin
    solved_count  INTEGER NOT NULL DEFAULT 0,
    submit_count  INTEGER NOT NULL DEFAULT 0,
    accept_count  INTEGER NOT NULL DEFAULT 0,
    rating        INTEGER NOT NULL DEFAULT 0,
    is_banned     INTEGER NOT NULL DEFAULT 0,
    created_at    TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS tags (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    name     TEXT NOT NULL UNIQUE,
    category TEXT NOT NULL DEFAULT 'algorithm',         -- algorithm | source | other
    color    TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS problems (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    display_id     TEXT    NOT NULL UNIQUE,
    title          TEXT    NOT NULL,
    difficulty     INTEGER NOT NULL DEFAULT 1,          -- 1..7
    description    TEXT    NOT NULL DEFAULT '',
    input_format   TEXT    NOT NULL DEFAULT '',
    output_format  TEXT    NOT NULL DEFAULT '',
    hint           TEXT    NOT NULL DEFAULT '',
    samples        TEXT    NOT NULL DEFAULT '[]',       -- JSON: [{input,output,explanation}]
    time_limit_ms  INTEGER NOT NULL DEFAULT 1000,
    memory_limit_mb INTEGER NOT NULL DEFAULT 256,
    judge_mode     TEXT    NOT NULL DEFAULT 'normal',   -- normal | spj
    checker_lang   TEXT    NOT NULL DEFAULT '',
    checker_source TEXT    NOT NULL DEFAULT '',
    case_count     INTEGER NOT NULL DEFAULT 0,
    submit_count   INTEGER NOT NULL DEFAULT 0,
    accept_count   INTEGER NOT NULL DEFAULT 0,
    is_public      INTEGER NOT NULL DEFAULT 1,
    created_at     TEXT    NOT NULL,
    updated_at     TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS problem_tags (
    problem_id INTEGER NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    tag_id     INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (problem_id, tag_id)
);

-- 测试数据：每次上传生成一个新版本，判题只用最新版本
CREATE TABLE IF NOT EXISTS testdata_versions (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    problem_id  INTEGER NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    version     INTEGER NOT NULL,
    case_count  INTEGER NOT NULL DEFAULT 0,
    checksum    TEXT    NOT NULL DEFAULT '',
    created_at  TEXT    NOT NULL,
    UNIQUE (problem_id, version)
);

CREATE TABLE IF NOT EXISTS testdata_cases (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    version_id INTEGER NOT NULL REFERENCES testdata_versions(id) ON DELETE CASCADE,
    idx        INTEGER NOT NULL,
    name       TEXT    NOT NULL DEFAULT '',
    input_data TEXT    NOT NULL DEFAULT '',
    output_data TEXT   NOT NULL DEFAULT '',
    input_size INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_testdata_cases_version ON testdata_cases(version_id, idx);

CREATE TABLE IF NOT EXISTS submissions (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    problem_id     INTEGER NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    contest_id     INTEGER REFERENCES contests(id) ON DELETE SET NULL,
    language       TEXT    NOT NULL DEFAULT 'cpp17',
    status         TEXT    NOT NULL DEFAULT 'pending',  -- pending | judging | finished
    verdict        TEXT    NOT NULL DEFAULT 'PENDING',  -- AC/WA/TLE/MLE/RE/CE/OLE/PE/SE
    score          INTEGER NOT NULL DEFAULT 0,
    time_used_ms   INTEGER NOT NULL DEFAULT 0,
    memory_used_kb INTEGER NOT NULL DEFAULT 0,
    code_length    INTEGER NOT NULL DEFAULT 0,
    source_code    TEXT    NOT NULL DEFAULT '',
    compile_message TEXT   NOT NULL DEFAULT '',
    total_cases    INTEGER NOT NULL DEFAULT 0,
    created_at     TEXT    NOT NULL,
    judged_at      TEXT
);

CREATE INDEX IF NOT EXISTS idx_submissions_problem ON submissions(problem_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_submissions_user ON submissions(user_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_submissions_contest ON submissions(contest_id);
CREATE INDEX IF NOT EXISTS idx_submissions_status ON submissions(status, id);

CREATE TABLE IF NOT EXISTS submission_cases (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    submission_id INTEGER NOT NULL REFERENCES submissions(id) ON DELETE CASCADE,
    idx           INTEGER NOT NULL,
    verdict       TEXT    NOT NULL,
    time_ms       INTEGER NOT NULL DEFAULT 0,
    memory_kb     INTEGER NOT NULL DEFAULT 0,
    score         INTEGER NOT NULL DEFAULT 0,
    message       TEXT    NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_submission_cases_sub ON submission_cases(submission_id, idx);

-- 每人每题的状态，供题库"已通过/尝试过"筛选
CREATE TABLE IF NOT EXISTS user_problem_status (
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    problem_id  INTEGER NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    status      TEXT    NOT NULL DEFAULT 'attempted',   -- attempted | solved
    attempts    INTEGER NOT NULL DEFAULT 0,
    first_ac_at TEXT,
    updated_at  TEXT    NOT NULL,
    PRIMARY KEY (user_id, problem_id)
);

CREATE TABLE IF NOT EXISTS discussions (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    problem_id   INTEGER REFERENCES problems(id) ON DELETE SET NULL,
    type         TEXT    NOT NULL DEFAULT 'discussion', -- discussion | solution
    title        TEXT    NOT NULL,
    content      TEXT    NOT NULL DEFAULT '',
    author_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    like_count   INTEGER NOT NULL DEFAULT 0,
    comment_count INTEGER NOT NULL DEFAULT 0,
    view_count   INTEGER NOT NULL DEFAULT 0,
    is_pinned    INTEGER NOT NULL DEFAULT 0,
    is_locked    INTEGER NOT NULL DEFAULT 0,
    created_at   TEXT    NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_discussions_problem ON discussions(problem_id);
CREATE INDEX IF NOT EXISTS idx_discussions_created ON discussions(created_at DESC);

CREATE TABLE IF NOT EXISTS comments (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    discussion_id INTEGER NOT NULL REFERENCES discussions(id) ON DELETE CASCADE,
    author_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    parent_id     INTEGER REFERENCES comments(id) ON DELETE CASCADE,
    content       TEXT    NOT NULL,
    like_count    INTEGER NOT NULL DEFAULT 0,
    created_at    TEXT    NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_comments_discussion ON comments(discussion_id, id);

-- 点赞通用表：target_type = discussion | comment
CREATE TABLE IF NOT EXISTS likes (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    target_type TEXT    NOT NULL,
    target_id   INTEGER NOT NULL,
    created_at  TEXT    NOT NULL,
    UNIQUE (user_id, target_type, target_id)
);

CREATE TABLE IF NOT EXISTS contests (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    title          TEXT    NOT NULL,
    description    TEXT    NOT NULL DEFAULT '',
    rule           TEXT    NOT NULL DEFAULT 'ACM',      -- ACM | OI
    start_time     TEXT    NOT NULL,
    end_time       TEXT    NOT NULL,
    freeze_minutes INTEGER NOT NULL DEFAULT 30,
    created_at     TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS contest_problems (
    contest_id INTEGER NOT NULL REFERENCES contests(id) ON DELETE CASCADE,
    problem_id INTEGER NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    alias      TEXT    NOT NULL,
    score      INTEGER NOT NULL DEFAULT 100,
    sort_order INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (contest_id, problem_id)
);

CREATE TABLE IF NOT EXISTS contest_participants (
    contest_id   INTEGER NOT NULL REFERENCES contests(id) ON DELETE CASCADE,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    registered_at TEXT   NOT NULL,
    PRIMARY KEY (contest_id, user_id)
);
