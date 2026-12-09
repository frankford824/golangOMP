package im

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Account struct {
	ID    int64
	Admin bool
}
type Actor func(*http.Request) Account

type CheckAsset func(*http.Request, int64) error
type CheckCard func(*http.Request, string, string) error

func Router(s *Store, g Gateway, actor Actor, checkAsset CheckAsset, checkCard CheckCard) http.Handler {
	r := gin.New()
	r.Use(gin.Recovery())
	v := r.Group("/v1/im", func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		a := actor(c.Request)
		if a.ID <= 0 {
			c.AbortWithStatusJSON(401, gin.H{"error": gin.H{"code": "AUTH_REQUIRED", "message": "请登录 OA"}})
			return
		}
		u, err := user(c.Request.Context(), s.ident(), a.ID, false)
		if err != nil {
			fail(c, err)
			c.Abort()
			return
		}
		if u.Status != "active" {
			c.AbortWithStatusJSON(401, gin.H{"error": gin.H{"code": "ACCOUNT_DISABLED", "message": "账号已停用"}})
			return
		}
		c.Set("account", a)
		c.Next()
	})
	account := func(c *gin.Context) Account { return c.MustGet("account").(Account) }
	id := func(c *gin.Context) int64 { return account(c).ID }
	cid := func(c *gin.Context) int64 { v, _ := strconv.ParseInt(c.Param("id"), 10, 64); return v }
	s.mountChat(v, g, id, cid)
	s.mountFiles(v, id, cid)
	v.GET("/conversations", func(c *gin.Context) { data, err := s.List(c.Request.Context(), id(c)); reply(c, data, err) })
	v.GET("/people", func(c *gin.Context) {
		q := strings.TrimSpace(c.Query("q"))
		if q == "" || len(q) > 240 {
			fail(c, ErrInvalid)
			return
		}
		data, err := s.Directory(c.Request.Context(), q)
		reply(c, data, err)
	})
	v.POST("/direct", func(c *gin.Context) {
		var req struct {
			Peer int64 `json:"peer_id"`
		}
		if !bind(c, &req) {
			return
		}
		data, err := s.Direct(c.Request.Context(), id(c), req.Peer)
		reply(c, data, err)
	})
	v.GET("/conversations/:id/messages", func(c *gin.Context) {
		after, err := strconv.ParseInt(c.DefaultQuery("after_seq", "0"), 10, 64)
		if err != nil || after < 0 || len(c.Query("q")) > 400 {
			fail(c, ErrInvalid)
			return
		}
		data, err := s.Messages(c.Request.Context(), cid(c), id(c), after, c.Query("q"))
		reply(c, data, err)
	})
	v.POST("/conversations/:id/messages", func(c *gin.Context) {
		var req MessageInput
		if !bind(c, &req) {
			return
		}
		if req.Asset > 0 && checkAsset != nil {
			if err := checkAsset(c.Request, req.Asset); err != nil {
				fail(c, err)
				return
			}
		}
		if req.CardKind != "" && checkCard != nil {
			if err := checkCard(c.Request, req.CardKind, req.CardID); err != nil {
				fail(c, err)
				return
			}
		}
		data, err := s.SendContent(c.Request.Context(), cid(c), id(c), req)
		reply(c, data, err)
	})
	v.PUT("/conversations/:id/invitations/:peer", func(c *gin.Context) {
		var req struct {
			First   int64      `json:"history_start_seq"`
			Expires *time.Time `json:"expires_at"`
		}
		if !bind(c, &req) {
			return
		}
		if req.First < 0 {
			fail(c, ErrInvalid)
			return
		}
		expiry := time.Now().UTC().AddDate(0, 0, 7)
		if req.Expires != nil {
			expiry = *req.Expires
		}
		peer, _ := strconv.ParseInt(c.Param("peer"), 10, 64)
		reply(c, gin.H{"expires_at": expiry}, s.Invite(c.Request.Context(), cid(c), id(c), peer, req.First, expiry, false))
	})
	v.DELETE("/conversations/:id/invitations/:peer", func(c *gin.Context) {
		peer, _ := strconv.ParseInt(c.Param("peer"), 10, 64)
		reply(c, gin.H{}, s.Invite(c.Request.Context(), cid(c), id(c), peer, 0, time.Time{}, true))
	})
	v.GET("/conversations/:id/invitations", func(c *gin.Context) {
		data, err := s.Invitations(c.Request.Context(), cid(c), id(c))
		reply(c, data, err)
	})
	v.GET("/realtime", func(c *gin.Context) {
		key, err := g.Token(id(c))
		if err == nil {
			_, err = s.DB.ExecContext(c.Request.Context(), `INSERT INTO im_online(user_id,expires_at) VALUES(?,UTC_TIMESTAMP(6)+INTERVAL 75 SECOND)
  ON DUPLICATE KEY UPDATE expires_at=VALUES(expires_at)`, id(c))
		}
		reply(c, gin.H{"token": key, "path": "/ws/im", "ttl": 60}, err)
	})
	return r
}
func bind(c *gin.Context, p any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 20*1024)
	if c.ShouldBindJSON(p) != nil {
		fail(c, ErrInvalid)
		return false
	}
	return true
}
func reply(c *gin.Context, v any, err error) {
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, gin.H{"data": v})
}
func fail(c *gin.Context, err error) {
	status, code, msg := 500, "IM_UNAVAILABLE", "消息服务暂时不可用"
	switch {
	case errors.Is(err, ErrDenied):
		status, code, msg = 403, "IM_FORBIDDEN", err.Error()
	case errors.Is(err, ErrInvalid):
		status, code, msg = 400, "IM_INVALID", err.Error()
	case errors.Is(err, ErrConflict):
		status, code, msg = 409, "IM_CONFLICT", err.Error()
	default:
		log.Printf("im route %s failed: %v", c.FullPath(), err)
	}
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": msg}})
}
