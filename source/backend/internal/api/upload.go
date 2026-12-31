package api

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// 允许的图片类型 -> 扩展名
var imageExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/jpg":  ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

// 允许的视频类型 -> 扩展名（浏览器能直接播的三种）
var videoExt = map[string]string{
	"video/mp4":       ".mp4",
	"video/webm":      ".webm",
	"video/quicktime": ".mov",
}

func randomName() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// saveUpload 把上传的图片写到 uploads/<sub>/ 下，返回可访问的相对 URL
func (a *API) saveUpload(c *gin.Context, field, sub string, maxBytes int64) (string, error) {
	return a.saveUploadWith(c, field, sub, maxBytes, imageExt, "只支持 jpg / png / webp / gif")
}

// saveUploadWith 同上，但可指定允许的 MIME -> 扩展名表和报错文案（视频用）
func (a *API) saveUploadWith(c *gin.Context, field, sub string, maxBytes int64, allow map[string]string, hint string) (string, error) {
	fh, err := c.FormFile(field)
	if err != nil {
		return "", fmt.Errorf("没有收到文件（字段名 %s）", field)
	}
	if maxBytes > 0 && fh.Size > maxBytes {
		return "", fmt.Errorf("文件太大，最多 %d MB；需要更大的额度，请到「工单中心」提「上传额度申请」", maxBytes/(1<<20))
	}
	ct := strings.ToLower(strings.TrimSpace(fh.Header.Get("Content-Type")))
	ext, ok := allow[ct]
	if !ok {
		// 有些浏览器不给 Content-Type，按扩展名兜底
		byName := map[string]string{
			".jpg": ".jpg", ".jpeg": ".jpg", ".png": ".png", ".webp": ".webp", ".gif": ".gif",
			".mp4": ".mp4", ".webm": ".webm", ".mov": ".mov",
		}
		if e, ok2 := byName[strings.ToLower(filepath.Ext(fh.Filename))]; ok2 {
			// 只接受这张表里本来就允许的扩展名
			for _, v := range allow {
				if v == e {
					ext, ok = e, true
					break
				}
			}
		}
		if !ok {
			return "", fmt.Errorf("%s", hint)
		}
	}

	dir := filepath.Join(a.cfg.UploadDir, sub)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("创建目录失败: %w", err)
	}
	name := randomName() + ext
	dst := filepath.Join(dir, name)

	src, err := fh.Open()
	if err != nil {
		return "", fmt.Errorf("读取上传文件失败: %w", err)
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		return "", fmt.Errorf("保存失败: %w", err)
	}
	defer out.Close()
	var reader io.Reader = src
	if maxBytes > 0 {
		reader = io.LimitReader(src, maxBytes)
	}
	if _, err := io.Copy(out, reader); err != nil {
		os.Remove(dst)
		return "", fmt.Errorf("写入失败: %w", err)
	}
	return "/uploads/" + sub + "/" + name, nil
}

// uploadAvatar 换头像：存文件 + 更新 users.avatar_url
func (a *API) uploadAvatar(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	url, err := a.saveUpload(c, "file", "avatars", 2<<20)
	if err != nil {
		a.fail(c, 400, err.Error())
		return
	}
	if _, err := a.db.Exec(`UPDATE users SET avatar_url = ? WHERE id = ?`, url, u.ID); err != nil {
		a.fail(c, 500, "保存头像失败")
		return
	}
	a.ok(c, gin.H{"avatarUrl": url})
}

// uploadImage 给 Markdown 编辑器用的通用图片上传
func (a *API) uploadImage(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	url, err := a.saveUpload(c, "file", "images", 5<<20)
	if err != nil {
		a.fail(c, 400, err.Error())
		return
	}
	a.ok(c, gin.H{"url": url})
}

// uploadVideo 给 Markdown 编辑器用的视频上传（正文里插视频）
func (a *API) uploadVideo(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	limit := a.uploadLimitBytes(c) // 0 = 不限：管理员 / 超管
	url, err := a.saveUploadWith(c, "file", "videos", limit, videoExt, "只支持 mp4 / webm / mov")
	if err != nil {
		a.fail(c, 400, err.Error())
		return
	}
	a.ok(c, gin.H{"url": url})
}

// uploadLimitBytes 上传上限（字节）：管理员 / 超管不限（返回 0），普通用户按 OJ_MAX_UPLOAD_MB，默认 512MB。
func (a *API) uploadLimitBytes(c *gin.Context) int64 {
	u := a.currentUser(c)
	if u != nil && (u.Role == "admin" || u.IsSuper) {
		return 0
	}
	mb := a.cfg.MaxUploadMB
	if mb <= 0 {
		mb = 512
	}
	return int64(mb) << 20
}
