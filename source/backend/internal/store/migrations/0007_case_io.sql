-- 0007_case_io.sql
-- 评测详情增强：把每个测试点的输入、你的输出、标准答案存下来，供页面做差异对比与数据下载

ALTER TABLE submission_cases ADD COLUMN input_data TEXT NOT NULL DEFAULT '';
ALTER TABLE submission_cases ADD COLUMN user_output TEXT NOT NULL DEFAULT '';
ALTER TABLE submission_cases ADD COLUMN expected_output TEXT NOT NULL DEFAULT '';
ALTER TABLE submission_cases ADD COLUMN diff_hint TEXT NOT NULL DEFAULT '';
