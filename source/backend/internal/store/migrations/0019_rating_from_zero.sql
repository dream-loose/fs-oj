-- rating 改成从 0 起步：没打过比赛就是 0 分，全靠比赛累加。
-- 老库里按 1500 起点写的「空账号」一并归零；真打过比赛的（rating_history 有记录）原样保留。
UPDATE users SET rating = 0
 WHERE rating = 1500 AND id NOT IN (SELECT user_id FROM rating_history);

UPDATE users SET max_rating = 0
 WHERE max_rating = 1500 AND id NOT IN (SELECT user_id FROM rating_history);
