-- 题面加「题目背景」：洛谷风格新建题目里，背景与描述分开写
ALTER TABLE problems ADD COLUMN background TEXT NOT NULL DEFAULT '';
