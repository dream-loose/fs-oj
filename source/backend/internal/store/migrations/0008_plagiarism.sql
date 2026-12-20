-- 代码查重：一次「跑一遍」记一条 run，命中的可疑提交对落在 pairs 里
CREATE TABLE IF NOT EXISTS plagiarism_runs (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  problem_id  INTEGER NOT NULL,
  days        INTEGER NOT NULL DEFAULT 30,
  threshold   REAL    NOT NULL DEFAULT 0.75,
  scanned     INTEGER NOT NULL DEFAULT 0,
  pairs       INTEGER NOT NULL DEFAULT 0,
  created_at  TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS plagiarism_pairs (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id      INTEGER NOT NULL,
  problem_id  INTEGER NOT NULL,
  sub_a       INTEGER NOT NULL,
  sub_b       INTEGER NOT NULL,
  user_a      INTEGER NOT NULL,
  user_b      INTEGER NOT NULL,
  similarity  REAL    NOT NULL,
  kind        TEXT    NOT NULL,
  shared      INTEGER NOT NULL DEFAULT 0,
  created_at  TEXT    NOT NULL,
  UNIQUE(problem_id, sub_a, sub_b)
);

CREATE INDEX IF NOT EXISTS idx_plagiarism_problem ON plagiarism_pairs(problem_id, similarity DESC);
CREATE INDEX IF NOT EXISTS idx_plagiarism_run ON plagiarism_pairs(run_id);
