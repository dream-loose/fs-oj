-- 比赛难度分级：Div.1（最难）~ Div.4（最易）。难度决定 rating 涨跌幅的大小。
ALTER TABLE contests        ADD COLUMN div INTEGER NOT NULL DEFAULT 3;
ALTER TABLE rating_history  ADD COLUMN div INTEGER NOT NULL DEFAULT 3;
