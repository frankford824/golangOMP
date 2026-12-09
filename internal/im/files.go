package im

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const chatFileLimit = 300 << 20

type FileStorage interface {
	Put(context.Context, string, string, string, string, int64, int64, io.Reader) (string, error)
	Open(context.Context, string) (io.ReadCloser, error)
}

type ChatFile struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	MIME         string `json:"mime_type"`
	Size         int64  `json:"size"`
	Key          string `json:"-"`
	Digest       string `json:"-"`
	Conversation int64  `json:"-"`
	Uploader     int64  `json:"-"`
}

const fileColumns = "id,file_name,mime_type,file_size,storage_key,sha256,conversation_id,uploader_id"

func getChatFile(ctx context.Context, q Queryer, id int64) (ChatFile, error) {
	return scanChatFile(q.QueryRowContext(ctx, "SELECT "+fileColumns+" FROM im_chat_files WHERE id=?", id))
}

func scanChatFile(row scanner) (ChatFile, error) {
	var out ChatFile
	err := row.Scan(&out.ID, &out.Name, &out.MIME, &out.Size, &out.Key, &out.Digest, &out.Conversation, &out.Uploader)
	if errors.Is(err, sql.ErrNoRows) {
		return out, ErrDenied
	}
	return out, err
}

func (s *Store) mountFiles(v *gin.RouterGroup, actor, conversation func(*gin.Context) int64) {
	v.POST("/conversations/:id/files", func(c *gin.Context) {
		if s.Files == nil {
			c.JSON(503, gin.H{"error": gin.H{"code": "IM_FILES_UNAVAILABLE", "message": "文件上传服务暂不可用"}})
			return
		}
		ctx, cid, userID := c.Request.Context(), conversation(c), actor(c)
		room, err := s.open(ctx, cid, userID)
		if err != nil || room.ReadOnly {
			if err == nil {
				err = ErrDenied
			}
			fail(c, err)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, chatFileLimit+(1<<20))
		header, err := c.FormFile("file")
		if c.Request.MultipartForm != nil {
			defer c.Request.MultipartForm.RemoveAll()
		}
		key := strings.TrimSpace(c.PostForm("client_upload_id"))
		parsed, keyErr := uuid.Parse(key)
		if err != nil || keyErr != nil || parsed.String() != key || header.Size <= 0 || header.Size > chatFileLimit {
			fail(c, ErrInvalid)
			return
		}
		name := strings.TrimSpace(path.Base(strings.ReplaceAll(header.Filename, "\\", "/")))
		if name == "" || name == "." || strings.ContainsAny(name, "\x00\r\n") || utf8.RuneCountInString(name) > 255 {
			fail(c, ErrInvalid)
			return
		}
		file, err := header.Open()
		if err != nil {
			fail(c, err)
			return
		}
		defer file.Close()
		first := make([]byte, 512)
		n, err := io.ReadFull(file, first)
		if err != nil && err != io.ErrUnexpectedEOF {
			fail(c, err)
			return
		}
		mimeType := http.DetectContentType(first[:n])
		if _, err = file.Seek(0, io.SeekStart); err != nil {
			fail(c, err)
			return
		}
		hasher := sha256.New()
		if read, e := io.Copy(hasher, file); e != nil || read != header.Size {
			fail(c, ErrInvalid)
			return
		}
		digest := hex.EncodeToString(hasher.Sum(nil))
		existing, err := scanChatFile(s.DB.QueryRowContext(ctx, "SELECT "+fileColumns+" FROM im_chat_files WHERE conversation_id=? AND uploader_id=? AND upload_key=?", cid, userID, key))
		if err == nil {
			if existing.Digest != digest || existing.Name != name {
				fail(c, ErrConflict)
				return
			}
			reply(c, existing, nil)
			return
		}
		if !errors.Is(err, ErrDenied) {
			fail(c, err)
			return
		}
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			fail(c, err)
			return
		}
		storageKey, err := s.Files.Put(ctx, fmt.Sprintf("OA-IM-%d", cid), key, name, mimeType, userID, header.Size, file)
		if err != nil {
			fail(c, err)
			return
		}
		saved, err := s.DB.ExecContext(ctx, `INSERT INTO im_chat_files
(conversation_id,uploader_id,upload_key,storage_key,file_name,mime_type,file_size,sha256,created_at)
VALUES(?,?,?,?,?,?,?,?,UTC_TIMESTAMP(6)) ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(id)`,
			cid, userID, key, storageKey, name, mimeType, header.Size, digest)
		if err != nil {
			fail(c, err)
			return
		}
		id, err := saved.LastInsertId()
		if err != nil {
			fail(c, err)
			return
		}
		out, err := getChatFile(ctx, s.DB, id)
		if err == nil && (out.Digest != digest || out.Name != name) {
			err = ErrConflict
		}
		reply(c, out, err)
	})

	v.GET("/conversations/:id/messages/:seq/file", func(c *gin.Context) {
		ctx := c.Request.Context()
		message, err := s.OneMessage(ctx, conversation(c), actor(c), parseSequence(c))
		if err != nil || message.ChatFile <= 0 || message.Revoked || s.Files == nil {
			if err == nil {
				err = ErrDenied
			}
			fail(c, err)
			return
		}
		file, err := getChatFile(ctx, s.DB, message.ChatFile)
		if err != nil {
			fail(c, err)
			return
		}
		source, err := s.Files.Open(ctx, file.Key)
		if err != nil {
			fail(c, err)
			return
		}
		defer source.Close()
		disposition := "attachment"
		if c.Query("preview") == "1" && (file.MIME == "image/png" || file.MIME == "image/jpeg" || file.MIME == "image/gif" || file.MIME == "image/webp") {
			disposition = "inline"
		}
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": file.Name}))
		c.DataFromReader(http.StatusOK, file.Size, file.MIME, source, nil)
	})
}
