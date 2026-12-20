-- 学术不端被核实 → 打「棕名」标记：名字后面挂一个「作弊者」牌子。
-- 只由工单大厅「举报核实」产生，管理员可撤销。
ALTER TABLE users ADD COLUMN cheat_mark INTEGER NOT NULL DEFAULT 0;
