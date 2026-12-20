package api

import (
	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

// contestLock 表示一道题当前被哪场进行中的比赛"占着"。
type contestLock struct {
	ContestID   int64
	ContestName string
}

// runningContestOf 找出正在占用这道题的比赛（start <= now <= end）。
// 赛前不锁：出题、配测试点、写题解都要进题目页。
func (a *API) runningContestOf(problemID int64) *contestLock {
	now := store.Now()
	var l contestLock
	err := a.db.QueryRow(`SELECT c.id, c.title FROM contest_problems cp
		JOIN contests c ON c.id = cp.contest_id
		WHERE cp.problem_id = ? AND c.start_time <= ? AND c.end_time >= ?
		ORDER BY c.start_time DESC LIMIT 1`, problemID, now, now).Scan(&l.ContestID, &l.ContestName)
	if err != nil {
		return nil
	}
	return &l
}

// registeredContest 是否报名了这场比赛。
func (a *API) registeredContest(contestID, userID int64) bool {
	var n int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM contest_participants WHERE contest_id = ? AND user_id = ?`,
		contestID, userID).Scan(&n)
	return n > 0
}

// contestLockedFor 判断这道题对当前用户是否锁着：
// 只在比赛进行中锁；管理员和已报名的人不受影响。
func (a *API) contestLockedFor(problemID int64, u *model.User) *contestLock {
	l := a.runningContestOf(problemID)
	if l == nil {
		return nil
	}
	if u != nil && (u.Role == "admin" || a.registeredContest(l.ContestID, u.ID)) {
		return nil
	}
	return l
}
