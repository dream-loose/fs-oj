-- 客户端判题节点的任务租约：记录哪条提交被哪个节点领走、什么时候领的。
-- 节点失联后超过租约时长会被回收，提交重新回到 pending，不会永远卡在 judging。
CREATE TABLE IF NOT EXISTS judge_leases (
    submission_id INTEGER PRIMARY KEY,
    node          TEXT NOT NULL DEFAULT '',
    claimed_at    TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_judge_leases_claimed ON judge_leases(claimed_at);
