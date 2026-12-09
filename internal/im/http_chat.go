package im

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func (s *Store) mountChat(v *gin.RouterGroup, g Gateway, actor, conversation func(*gin.Context) int64) {
	v.GET("/conversations/:id/assets", func(c *gin.Context) {
		before, err := strconv.ParseInt(c.DefaultQuery("before_seq", "0"), 10, 64)
		if err != nil || before < 0 {
			fail(c, ErrInvalid)
			return
		}
		out, err := s.SharedAssets(c.Request.Context(), conversation(c), actor(c), before)
		reply(c, out, err)
	})
	v.POST("/groups", func(c *gin.Context) {
		var req struct {
			Key     string  `json:"client_group_id"`
			Name    string  `json:"name"`
			Members []int64 `json:"member_ids"`
		}
		if !bind(c, &req) {
			return
		}
		out, err := s.CreateGroup(c.Request.Context(), actor(c), req.Key, req.Name, req.Members)
		reply(c, out, err)
	})
	v.GET("/conversations/:id/group", func(c *gin.Context) {
		out, err := s.GroupMembers(c.Request.Context(), conversation(c), actor(c))
		reply(c, out, err)
	})
	v.POST("/conversations/:id/group", func(c *gin.Context) {
		var req GroupUpdate
		if !bind(c, &req) {
			return
		}
		err := s.UpdateGroup(c.Request.Context(), conversation(c), actor(c), req)
		if err == nil && req.Action == "remove" && req.Peer > 0 {
			_ = g.Hint(c.Request.Context(), []int64{req.Peer})
		}
		reply(c, gin.H{}, err)
	})
	v.PUT("/conversations/:id/state", func(c *gin.Context) {
		var req ConversationState
		if !bind(c, &req) {
			return
		}
		reply(c, gin.H{}, s.SetState(c.Request.Context(), conversation(c), actor(c), req))
	})
	v.PUT("/conversations/:id/pin", func(c *gin.Context) {
		var req struct {
			Seq *int64 `json:"seq"`
		}
		if !bind(c, &req) {
			return
		}
		if req.Seq == nil {
			fail(c, ErrInvalid)
			return
		}
		reply(c, gin.H{}, s.PinMessage(c.Request.Context(), conversation(c), actor(c), *req.Seq))
	})
	v.GET("/conversations/:id/messages/:seq", func(c *gin.Context) {
		out, err := s.OneMessage(c.Request.Context(), conversation(c), actor(c), parseSequence(c))
		reply(c, out, err)
	})
	v.PATCH("/conversations/:id/messages/:seq", func(c *gin.Context) {
		var req struct {
			Body *string `json:"body"`
		}
		if !bind(c, &req) {
			return
		}
		if req.Body == nil {
			fail(c, ErrInvalid)
			return
		}
		reply(c, gin.H{}, s.ChangeMessage(c.Request.Context(), conversation(c), actor(c), parseSequence(c), req.Body))
	})
	v.DELETE("/conversations/:id/messages/:seq", func(c *gin.Context) {
		reply(c, gin.H{}, s.ChangeMessage(c.Request.Context(), conversation(c), actor(c), parseSequence(c), nil))
	})
}

func parseSequence(c *gin.Context) int64 {
	n, _ := strconv.ParseInt(c.Param("seq"), 10, 64)
	return n
}
