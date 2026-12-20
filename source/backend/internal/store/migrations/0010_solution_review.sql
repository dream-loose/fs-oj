-- 题解审核：type='solution' 的帖子先入 pending，管理员审核通过后才对外展示。
-- 讨论帖（type='discussion'）沿用默认值 approved，保持"发完就能看"。
ALTER TABLE discussions ADD COLUMN status TEXT NOT NULL DEFAULT 'approved';
ALTER TABLE discussions ADD COLUMN review_note TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_discussions_status ON discussions(type, status);
