-- 学习中心：管理员维护的学习资料（题单式文章、讲义、外部链接）
CREATE TABLE IF NOT EXISTS learning_resources (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    title        TEXT NOT NULL,
    category     TEXT NOT NULL DEFAULT 'basic',   -- basic 入门 / algo 算法 / ds 数据结构 / math 数学 / contest 比赛 / tool 工具 / other
    level        TEXT NOT NULL DEFAULT 'easy',    -- easy 入门 / medium 普及 / hard 提高 / expert 省选
    summary      TEXT NOT NULL DEFAULT '',
    content      TEXT NOT NULL DEFAULT '',
    link_url     TEXT NOT NULL DEFAULT '',
    problem_refs TEXT NOT NULL DEFAULT '',
    is_visible   INTEGER NOT NULL DEFAULT 1,
    view_count   INTEGER NOT NULL DEFAULT 0,
    author_id    INTEGER NOT NULL DEFAULT 0,
    author_name  TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_learning_category ON learning_resources(category, id);
