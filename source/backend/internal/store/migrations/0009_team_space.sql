-- 0009_team_space.sql
-- 团队私有资源：题目 / 题单 / 比赛都可以归属某个团队（owner_team_id = 0 表示公共资源）
-- 外加：kind 区分「普通题单」和「布置作业时自动生成的题单」（后者不在题单广场出现）

ALTER TABLE problems ADD COLUMN owner_team_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE training_lists ADD COLUMN owner_team_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE training_lists ADD COLUMN kind TEXT NOT NULL DEFAULT 'normal';
ALTER TABLE contests ADD COLUMN owner_team_id INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_problems_owner ON problems(owner_team_id);
CREATE INDEX IF NOT EXISTS idx_training_owner ON training_lists(owner_team_id);
CREATE INDEX IF NOT EXISTS idx_contests_owner ON contests(owner_team_id);
