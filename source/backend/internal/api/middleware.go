package api

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"fs-oj/backend/internal/model"
)

type claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func (a *API) signToken(u *model.User) (string, error) {
	now := time.Now()
	c := claims{
		Role: u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   itoa(u.ID),
			Issuer:    "local-oj",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(a.cfg.TokenTTL)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(a.cfg.JWTSecret))
}

func (a *API) parseToken(raw string) (int64, error) {
	token, err := jwt.ParseWithClaims(raw, &claims{}, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(a.cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return 0, err
	}
	c, ok := token.Claims.(*claims)
	if !ok {
		return 0, jwt.ErrTokenInvalidClaims
	}
	return atoi64(c.Subject), nil
}

func (a *API) loadUserByID(id int64) (*model.User, error) {
	row := a.db.QueryRow(`SELECT id, username, nickname, email, avatar_url, bio, role,
		solved_count, submit_count, accept_count, rating, max_rating, is_banned, is_super, created_at, password_hash, cheat_mark
		FROM users WHERE id = ?`, id)
	return scanUser(row)
}

func (a *API) userFromRequest(c *gin.Context) *model.User {
	header := c.GetHeader("Authorization")
	if header == "" {
		return nil
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return nil
	}
	id, err := a.parseToken(strings.TrimSpace(parts[1]))
	if err != nil || id == 0 {
		return nil
	}
	u, err := a.loadUserByID(id)
	if err != nil {
		return nil
	}
	return u
}

// AuthRequired 必须登录
func (a *API) AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		u := a.userFromRequest(c)
		if u == nil {
			a.fail(c, 401, "未登录或登录已失效")
			return
		}
		if u.IsBanned {
			a.fail(c, 403, "该账号已被封禁")
			return
		}
		c.Set("user", u)
		c.Next()
	}
}

// OptionalAuth 有就带上，没有也放行
func (a *API) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if u := a.userFromRequest(c); u != nil && !u.IsBanned {
			c.Set("user", u)
		}
		c.Next()
	}
}

// AdminOnly 管理员
func (a *API) AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		u := a.currentUser(c)
		if u == nil {
			a.fail(c, 401, "未登录")
			return
		}
		if u.Role != "admin" {
			a.fail(c, 403, "需要管理员权限")
			return
		}
		c.Next()
	}
}

func hashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}

func checkPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanUser(s scanner) (*model.User, error) {
	u := &model.User{}
	var banned, super, cheat int
	err := s.Scan(&u.ID, &u.Username, &u.Nickname, &u.Email, &u.AvatarURL, &u.Bio, &u.Role,
		&u.SolvedCount, &u.SubmitCount, &u.AcceptCount, &u.Rating, &u.MaxRating, &banned, &super, &u.CreatedAt, &u.PasswordHash, &cheat)
	if err != nil {
		return nil, err
	}
	u.IsBanned = banned == 1
	u.IsSuper = super == 1
	u.CheatMark = cheat == 1
	return u, nil
}

func itoa(v int64) string {
	return strconv.FormatInt(v, 10)
}
