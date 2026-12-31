-- 公共题（P 开头）题号整体重排：原 P1001 起改为 P10001 起，按题目 id 顺序连续编号。
-- 先用临时表快照住序号，再整体改号，避免边改边计数和 display_id 唯一约束打架。
DROP TABLE IF EXISTS _rebase_snap;
CREATE TEMP TABLE _rebase_snap AS SELECT id AS pid FROM problems WHERE display_id GLOB 'P[0-9]*';
UPDATE problems SET display_id = 'X' || id WHERE display_id GLOB 'P[0-9]*';
UPDATE problems SET display_id = 'P' || (10000 + (
  SELECT COUNT(*) FROM _rebase_snap s WHERE s.pid <= problems.id
)) WHERE display_id GLOB 'X[0-9]*';
DROP TABLE _rebase_snap;
