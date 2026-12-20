-- 0012_team_training_public.sql
-- 团队题单可公开：题单广场要按 is_public 过滤，团队私有题单只看成员
CREATE INDEX IF NOT EXISTS idx_training_public ON training_lists(is_public, kind);
