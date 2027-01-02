package api

import "errors"

// purgeStats 删一道题时连带清掉的数据量，返回给前端提示「删干净了」
type purgeStats struct {
	Submissions      int `json:"submissions"`
	SubmissionCases  int `json:"submissionCases"`
	UserStatus       int `json:"userStatus"`
	Favorites        int `json:"favorites"`
	TrainingItems    int `json:"trainingItems"`
	ContestLinks     int `json:"contestLinks"`
	TestdataCases    int `json:"testdataCases"`
	TestdataVersions int `json:"testdataVersions"`
	Discussions      int `json:"discussions"`
	Plagiarism       int `json:"plagiarism"`
}

// purgeProblem 物理删除一道题：评测记录、测试点、题解讨论、题单/比赛引用、收藏、查重结果一起清掉，
// 删完重算受影响用户的提交数与过题数，免得个人主页、排行榜留下幽灵数据。
func (a *API) purgeProblem(pid int64) (purgeStats, error) {
	var st purgeStats
	tx, err := a.db.Begin()
	if err != nil {
		return st, err
	}
	defer func() { _ = tx.Rollback() }()

	users := make([]int64, 0, 32)
	if rows, err := tx.Query(`SELECT DISTINCT user_id FROM submissions WHERE problem_id = ?`, pid); err == nil {
		for rows.Next() {
			var uid int64
			if rows.Scan(&uid) == nil {
				users = append(users, uid)
			}
		}
		rows.Close()
	}

	exec := func(count *int, q string, args ...any) error {
		res, err := tx.Exec(q, args...)
		if err != nil {
			return err
		}
		if n, e := res.RowsAffected(); e == nil {
			*count = int(n)
		}
		return nil
	}

	// 顺序：被引用的先删，最后删题目本身
	steps := []struct {
		n *int
		q string
	}{
		{&st.SubmissionCases, `DELETE FROM submission_cases WHERE submission_id IN (SELECT id FROM submissions WHERE problem_id = ?)`},
		{&st.Submissions, `DELETE FROM submissions WHERE problem_id = ?`},
		{&st.UserStatus, `DELETE FROM user_problem_status WHERE problem_id = ?`},
		{&st.Favorites, `DELETE FROM favorites WHERE problem_id = ?`},
		{&st.TrainingItems, `DELETE FROM training_items WHERE problem_id = ?`},
		{&st.ContestLinks, `DELETE FROM contest_problems WHERE problem_id = ?`},
		{&st.TestdataCases, `DELETE FROM testdata_cases WHERE version_id IN (SELECT id FROM testdata_versions WHERE problem_id = ?)`},
		{&st.TestdataVersions, `DELETE FROM testdata_versions WHERE problem_id = ?`},
		{&st.Plagiarism, `DELETE FROM plagiarism_pairs WHERE problem_id = ?`},
	}
	for _, s := range steps {
		if err := exec(s.n, s.q, pid); err != nil {
			return st, err
		}
	}
	// 查重记录（run 表）单独清，题目没了留着也没意义
	if _, err := tx.Exec(`DELETE FROM plagiarism_runs WHERE problem_id = ?`, pid); err != nil {
		return st, err
	}

	// 题解/讨论：先把多态点赞清掉，再删评论，最后删主题
	if _, err := tx.Exec(`DELETE FROM likes WHERE target_type = 'discussion' AND target_id IN (SELECT id FROM discussions WHERE problem_id = ?)`, pid); err != nil {
		return st, err
	}
	if _, err := tx.Exec(`DELETE FROM likes WHERE target_type = 'comment' AND target_id IN (SELECT id FROM comments WHERE discussion_id IN (SELECT id FROM discussions WHERE problem_id = ?))`, pid); err != nil {
		return st, err
	}
	if _, err := tx.Exec(`DELETE FROM comments WHERE discussion_id IN (SELECT id FROM discussions WHERE problem_id = ?)`, pid); err != nil {
		return st, err
	}
	if err := exec(&st.Discussions, `DELETE FROM discussions WHERE problem_id = ?`, pid); err != nil {
		return st, err
	}

	var removed int
	if err := exec(&removed, `DELETE FROM problems WHERE id = ?`, pid); err != nil {
		return st, err
	}
	if removed == 0 {
		return st, errors.New("题目不存在")
	}

	// 重算受影响用户的计数
	for _, uid := range users {
		var subCnt, acCnt, solved int
		_ = tx.QueryRow(`SELECT COUNT(*) FROM submissions WHERE user_id = ?`, uid).Scan(&subCnt)
		_ = tx.QueryRow(`SELECT COUNT(*) FROM submissions WHERE user_id = ? AND verdict = 'AC'`, uid).Scan(&acCnt)
		_ = tx.QueryRow(`SELECT COUNT(*) FROM user_problem_status WHERE user_id = ? AND status = 'solved'`, uid).Scan(&solved)
		if _, err := tx.Exec(`UPDATE users SET submit_count = ?, accept_count = ?, solved_count = ? WHERE id = ?`,
			subCnt, acCnt, solved, uid); err != nil {
			return st, err
		}
	}

	if err := tx.Commit(); err != nil {
		return st, err
	}
	return st, nil
}
