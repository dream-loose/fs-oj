package model

// Paged 统一分页返回结构，和前端 Paged<T> 对齐
type Paged[T any] struct {
	List     []T `json:"list"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type User struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Nickname    string `json:"nickname"`
	Email       string `json:"email"`
	AvatarURL   string `json:"avatarUrl"`
	Bio         string `json:"bio"`
	Role        string `json:"role"`
	SolvedCount int    `json:"solvedCount"`
	SubmitCount int    `json:"submitCount"`
	AcceptCount int    `json:"acceptCount"`
	Rating      int    `json:"rating"`
	MaxRating   int    `json:"maxRating"`
	IsBanned    bool   `json:"isBanned"`
	IsSuper     bool   `json:"isSuper"`
	CheatMark   bool   `json:"cheatMark"`
	CreatedAt   string `json:"createdAt"`

	PasswordHash string `json:"-"`
}

type Tag struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Color    string `json:"color"`
}

type Sample struct {
	Input       string `json:"input"`
	Output      string `json:"output"`
	Explanation string `json:"explanation,omitempty"`
}

type Problem struct {
	ID            int64    `json:"id"`
	DisplayID     string   `json:"displayId"`
	Title         string   `json:"title"`
	Difficulty    int      `json:"difficulty"`
	Background    string   `json:"background"`
	Description   string   `json:"description"`
	InputFormat   string   `json:"inputFormat"`
	OutputFormat  string   `json:"outputFormat"`
	Hint          string   `json:"hint"`
	Samples       []Sample `json:"samples"`
	TimeLimitMs   int      `json:"timeLimitMs"`
	MemoryLimitMb int      `json:"memoryLimitMb"`
	JudgeMode     string   `json:"judgeMode"`
	CaseCount     int      `json:"caseCount"`
	Tags          []Tag    `json:"tags"`
	SubmitCount   int      `json:"submitCount"`
	AcceptCount   int      `json:"acceptCount"`
	IsPublic      bool     `json:"isPublic"`
	Visibility    string   `json:"visibility"`
	OwnerUserID   int64    `json:"ownerUserId"`
	OwnerUserName string   `json:"ownerUserName,omitempty"`
	OwnerTeamID   int64    `json:"ownerTeamId"`
	OwnerTeamName string   `json:"ownerTeamName,omitempty"`
	MyStatus      string   `json:"myStatus"`
	MyFavorite    bool     `json:"myFavorite"`
	// 题目正挂在进行中的比赛里（详情接口即时算，不落库）：比赛中不展示题解
	InContest bool   `json:"inContest,omitempty"`
	CreatedAt string `json:"createdAt"`

	CheckerLang   string `json:"checkerLang,omitempty"`
	CheckerSource string `json:"-"`
}

// Chapter 训练路径里的一章：讲解内容 + 一组练习 + 解锁阈值
type Chapter struct {
	ID          int64  `json:"id"`
	Ordinal     int    `json:"ordinal"`
	Group       string `json:"group"`
	Title       string `json:"title"`
	Summary     string `json:"summary"`
	Content     string `json:"content,omitempty"`
	PassPercent int    `json:"passPercent"`
	Enabled     bool   `json:"enabled"`

	// 下面几项按当前用户即时算
	Total    int    `json:"total"`
	Solved   int    `json:"solved"`
	Percent  int    `json:"percent"`
	Unlocked bool   `json:"unlocked"`
	LockedBy string `json:"lockedBy,omitempty"`
	NeedPct  int    `json:"needPct,omitempty"`
}

// ChapterProblem 章内一道练习，带我这题的状态
type ChapterProblem struct {
	ID         int64  `json:"id"`
	ProblemID  int64  `json:"problemId"`
	DisplayID  string `json:"displayId"`
	Title      string `json:"title"`
	Difficulty int    `json:"difficulty"`
	Ordinal    int    `json:"ordinal"`
	Status     string `json:"status"`
}

type CaseResult struct {
	Index    int    `json:"index"`
	Verdict  string `json:"verdict"`
	TimeMs   int    `json:"timeMs"`
	MemoryKb int    `json:"memoryKb"`
	Score    int    `json:"score"`
	Message  string `json:"message,omitempty"`
	// DiffHint 第一处差异的中文说明，例如「第 2 行第 5 列：读到 5，期望 4」
	DiffHint string `json:"diffHint,omitempty"`
}

type Submission struct {
	ID               int64        `json:"id"`
	UserID           int64        `json:"userId"`
	Username         string       `json:"username"`
	Nickname         string       `json:"nickname"`
	AuthorRole       string       `json:"authorRole"`
	AuthorCheat      bool         `json:"authorCheat"`
	ProblemID        int64        `json:"problemId"`
	ProblemDisplayID string       `json:"problemDisplayId"`
	ProblemTitle     string       `json:"problemTitle"`
	ContestID        *int64       `json:"contestId"`
	Language         string       `json:"language"`
	Status           string       `json:"status"`
	Verdict          string       `json:"verdict"`
	Score            int          `json:"score"`
	TimeUsedMs       int          `json:"timeUsedMs"`
	MemoryUsedKb     int          `json:"memoryUsedKb"`
	CodeLength       int          `json:"codeLength"`
	SourceCode       string       `json:"sourceCode"`
	CodeHidden       bool         `json:"codeHidden"`
	CompileMessage   string       `json:"compileMessage"`
	Cases            []CaseResult `json:"cases"`
	TotalCases       int          `json:"totalCases"`
	QueueAhead       int          `json:"queueAhead"`
	CreatedAt        string       `json:"createdAt"`
	JudgedAt         string       `json:"judgedAt,omitempty"`
}

type Discussion struct {
	ID               int64     `json:"id"`
	ProblemID        *int64    `json:"problemId"`
	ProblemDisplayID string    `json:"problemDisplayId,omitempty"`
	Type             string    `json:"type"`
	Title            string    `json:"title"`
	Content          string    `json:"content"`
	AuthorID         int64     `json:"authorId"`
	AuthorName       string    `json:"authorName"`
	AuthorAvatar     string    `json:"authorAvatar,omitempty"`
	AuthorRole       string    `json:"authorRole,omitempty"`
	AuthorCheat      bool      `json:"authorCheat,omitempty"`
	LikeCount        int       `json:"likeCount"`
	CommentCount     int       `json:"commentCount"`
	ViewCount        int       `json:"viewCount"`
	Liked            bool      `json:"liked"`
	IsPinned         bool      `json:"isPinned"`
	IsLocked         bool      `json:"isLocked"`
	Status           string    `json:"status"`
	ReviewNote       string    `json:"reviewNote,omitempty"`
	CreatedAt        string    `json:"createdAt"`
	Comments         []Comment `json:"comments,omitempty"`
}

type Comment struct {
	ID           int64  `json:"id"`
	DiscussionID int64  `json:"discussionId"`
	AuthorID     int64  `json:"authorId"`
	AuthorName   string `json:"authorName"`
	AuthorAvatar string `json:"authorAvatar"`
	Content      string `json:"content"`
	LikeCount    int    `json:"likeCount"`
	Liked        bool   `json:"liked"`
	CreatedAt    string `json:"createdAt"`
	ParentID     *int64 `json:"parentId"`
}

type Contest struct {
	ID               int64  `json:"id"`
	Title            string `json:"title"`
	Description      string `json:"description"`
	Rule             string `json:"rule"`
	StartTime        string `json:"startTime"`
	EndTime          string `json:"endTime"`
	FreezeMinutes    int    `json:"freezeMinutes"`
	Status           string `json:"status"`
	OwnerTeamID      int64  `json:"ownerTeamId"`
	OwnerTeamName    string `json:"ownerTeamName,omitempty"`
	ProblemCount     int    `json:"problemCount"`
	ParticipantCount int    `json:"participantCount"`
	Rated            bool   `json:"rated"`
	RatedAt          string `json:"ratedAt,omitempty"`
	// 难度分级 1..4，Div.1 最难、Div.4 最易；难度决定 rating 涨跌幅的大小
	Div      int    `json:"div"`
	HostTeam string `json:"hostTeam,omitempty"`
	// 团队赛的最新审核工单状态：pending / approved / rejected / 空
	ReqStatus  string           `json:"reqStatus,omitempty"`
	Registered bool             `json:"registered"`
	Problems   []ContestProblem `json:"problems,omitempty"`
}

type ContestProblem struct {
	ProblemID     int64  `json:"problemId"`
	DisplayID     string `json:"displayId"`
	Alias         string `json:"alias"`
	Title         string `json:"title"`
	Score         int    `json:"score"`
	AcceptedCount int    `json:"acceptedCount"`
}

type Scoreboard struct {
	Rule     string          `json:"rule"`
	Frozen   bool            `json:"frozen"`
	FreezeAt *string         `json:"freezeAt"`
	Rows     []ScoreboardRow `json:"rows"`
	Total    int             `json:"total"`
}

type ScoreboardRow struct {
	Rank      int              `json:"rank"`
	UserID    int64            `json:"userId"`
	Username  string           `json:"username"`
	Nickname  string           `json:"nickname"`
	Role      string           `json:"role,omitempty"`
	CheatMark bool             `json:"cheatMark,omitempty"`
	Solved    int              `json:"solved"`
	Penalty   int              `json:"penalty"`
	Score     int              `json:"score"`
	Cells     []ScoreboardCell `json:"cells"`
}

type ScoreboardCell struct {
	Alias       string `json:"alias"`
	Verdict     string `json:"verdict"`
	Attempts    int    `json:"attempts"`
	Score       int    `json:"score"`
	TimeMinutes int    `json:"timeMinutes"`
}

type TestdataVersion struct {
	Version     int                `json:"version"`
	CaseCount   int                `json:"caseCount"`
	CheckerLang string             `json:"checkerLang,omitempty"`
	Checksum    string             `json:"checksum"`
	CreatedAt   string             `json:"createdAt"`
	Cases       []TestdataCaseInfo `json:"cases"`
}

type TestdataCaseInfo struct {
	Name   string `json:"name"`
	SizeKb int    `json:"sizeKb"`
}

// TestdataCaseDetail 是后台在线编辑用的单个测试点全文（过大时截断）
type TestdataCaseDetail struct {
	Idx         int    `json:"idx"`
	Name        string `json:"name"`
	Input       string `json:"input"`
	Output      string `json:"output"`
	InputBytes  int    `json:"inputBytes"`
	OutputBytes int    `json:"outputBytes"`
	InputLines  int    `json:"inputLines"`
	OutputLines int    `json:"outputLines"`
	Truncated   bool   `json:"truncated"`
}

type JudgeHealth struct {
	Online      bool    `json:"online"`
	Mode        string  `json:"mode"`
	Version     string  `json:"version"`
	Workers     int     `json:"workers"`
	Running     int     `json:"running"`
	QueueLength int     `json:"queueLength"`
	Uptime      string  `json:"uptime"`
	CPUUsage    float64 `json:"cpuUsage"`
	MemoryUsage float64 `json:"memoryUsage"`
}

type StatsOverview struct {
	ProblemCount         int        `json:"problemCount"`
	UserCount            int        `json:"userCount"`
	SubmissionCount      int        `json:"submissionCount"`
	TodaySubmissionCount int        `json:"todaySubmissionCount"`
	AcceptRate           float64    `json:"acceptRate"`
	RecentAC             []RecentAC `json:"recentAc"`
}

type RecentAC struct {
	ID               int64  `json:"id"`
	Username         string `json:"username"`
	ProblemDisplayID string `json:"problemDisplayId"`
	ProblemTitle     string `json:"problemTitle"`
	Time             string `json:"time"`
}

type RankRow struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Nickname    string `json:"nickname"`
	SolvedCount int    `json:"solvedCount"`
	Rating      int    `json:"rating"`
	MaxRating   int    `json:"maxRating"`
}

type Announcement struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Level     string `json:"level"`
	IsPinned  bool   `json:"isPinned"`
	IsVisible bool   `json:"isVisible"`
	AuthorID  int64  `json:"authorId"`
	Author    string `json:"author"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type FavoriteItem struct {
	Problem Problem `json:"problem"`
	FavAt   string  `json:"favAt"`
}

// RatingPoint 是个人主页趋势图上的一个点：一场比赛一次结算
type RatingPoint struct {
	ContestID    int64  `json:"contestId"`
	ContestTitle string `json:"contestTitle"`
	Rank         int    `json:"rank"`
	Total        int    `json:"total"`
	OldRating    int    `json:"oldRating"`
	NewRating    int    `json:"newRating"`
	Delta        int    `json:"delta"`
	Performance  int    `json:"performance"`
	Div          int    `json:"div"`
	CreatedAt    string `json:"createdAt"`
}

// ContestRequest 公开 Rated 赛审核工单
type ContestRequest struct {
	ID            int64  `json:"id"`
	ContestID     int64  `json:"contestId"`
	TeamID        int64  `json:"teamId"`
	TeamName      string `json:"teamName"`
	ApplicantID   int64  `json:"applicantId"`
	ApplicantName string `json:"applicantName"`
	Note          string `json:"note"`
	Div           int    `json:"div"`
	ProblemCount  int    `json:"problemCount"`
	Status        string `json:"status"`
	ReviewerName  string `json:"reviewerName"`
	ReviewNote    string `json:"reviewNote"`
	CreatedAt     string `json:"createdAt"`
	ReviewedAt    string `json:"reviewedAt"`

	// 列表里顺带带出来的比赛信息
	ContestTitle     string `json:"contestTitle"`
	Rule             string `json:"rule"`
	StartTime        string `json:"startTime"`
	EndTime          string `json:"endTime"`
	ContestOwnerTeam int64  `json:"contestOwnerTeam"`
	ContestRated     bool   `json:"contestRated"`
	RatedAt          string `json:"ratedAt"`
}

// Ticket 通用工单：举报 / 申诉 / 建议
type Ticket struct {
	ID           int64  `json:"id"`
	Kind         string `json:"kind"`
	Category     string `json:"category"`
	Title        string `json:"title"`
	Content      string `json:"content"`
	ReporterID   int64  `json:"reporterId"`
	ReporterName string `json:"reporterName"`
	TargetType   string `json:"targetType"`
	TargetID     int64  `json:"targetId"`
	TargetLabel  string `json:"targetLabel"`
	Status       string `json:"status"`
	HandlerID    int64  `json:"handlerId"`
	HandlerName  string `json:"handlerName"`
	Reply        string `json:"reply"`
	CreditAction string `json:"creditAction"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
	HandledAt    string `json:"handledAt"`
}
