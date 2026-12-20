-- 0011_problem_visibility.sql
-- 题目三态可见性 + 个人题库归属。
--   visibility = 'public'  公开：谁都能在题库里看到
--   visibility = 'private' 私有：只有归属者（owner_user_id 本人 / owner_team_id 的团队成员）能看到
--   visibility = 'contest' 赛时：平时谁都看不到，只有包含它的比赛正在进行、且自己报了名才可见
-- 归属：owner_team_id > 0 → 团队题库；owner_user_id > 0 → 个人题库；都为 0 → 公共题库。

ALTER TABLE problems ADD COLUMN owner_user_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE problems ADD COLUMN visibility TEXT NOT NULL DEFAULT 'public';

-- 回填历史数据：团队题和个人私有题都算 private，其余保持 public
UPDATE problems SET visibility = 'private' WHERE owner_team_id > 0;
UPDATE problems SET visibility = 'private' WHERE is_public = 0 AND owner_team_id = 0;

CREATE INDEX IF NOT EXISTS idx_problems_owner_user ON problems(owner_user_id);
CREATE INDEX IF NOT EXISTS idx_problems_visibility ON problems(visibility);
