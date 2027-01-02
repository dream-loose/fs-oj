-- 0025_perf_indexes.sql 高频查询索引：统计、题库列表、提交列表、题库筛选、点赞与比赛
CREATE INDEX IF NOT EXISTS idx_submissions_verdict_id ON submissions(verdict, id DESC);
CREATE INDEX IF NOT EXISTS idx_submissions_created_at ON submissions(created_at);
CREATE INDEX IF NOT EXISTS idx_submissions_user_problem ON submissions(user_id, problem_id, verdict);
CREATE INDEX IF NOT EXISTS idx_submissions_problem_verdict ON submissions(problem_id, verdict, time_used_ms);
CREATE INDEX IF NOT EXISTS idx_problem_tags_tag ON problem_tags(tag_id, problem_id);
CREATE INDEX IF NOT EXISTS idx_likes_target ON likes(target_type, target_id, user_id);
CREATE INDEX IF NOT EXISTS idx_contest_problems_problem ON contest_problems(problem_id, contest_id);
CREATE INDEX IF NOT EXISTS idx_contests_time ON contests(start_time, end_time);
CREATE INDEX IF NOT EXISTS idx_discussions_type_created ON discussions(type, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_discussions_author ON discussions(author_id);
CREATE INDEX IF NOT EXISTS idx_users_rating ON users(role, rating DESC, max_rating DESC, id);
CREATE INDEX IF NOT EXISTS idx_users_solved ON users(is_banned, solved_count DESC, id);
CREATE INDEX IF NOT EXISTS idx_user_problem_status_problem ON user_problem_status(problem_id, status);
CREATE INDEX IF NOT EXISTS idx_comments_author ON comments(author_id);CREATE INDEX IF NOT EXISTS idx_submissions_contest_problem ON submissions(contest_id, problem_id, verdict);
