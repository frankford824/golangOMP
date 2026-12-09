package im

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type Gateway struct {
	URL, Key, Secret string
	Client           *http.Client
}

func channel(id int64) string { return "im_user_" + strconv.FormatInt(id, 10) }
func (g Gateway) Token(id int64) (string, error) {
	if len(g.Secret) < 32 {
		return "", errors.New("IM 网关未配置")
	}
	encoded := base64.RawURLEncoding
	h := encoded.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims, err := json.Marshal(map[string]any{"sub": strconv.FormatInt(id, 10), "exp": time.Now().Add(60 * time.Second).Unix(), "channels": []string{channel(id)}})
	if err != nil {
		return "", err
	}
	input := h + "." + encoded.EncodeToString(claims)
	mac := hmac.New(sha256.New, []byte(g.Secret))
	mac.Write([]byte(input))
	return input + "." + encoded.EncodeToString(mac.Sum(nil)), nil
}
func (g Gateway) Hint(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	channels := make([]string, len(ids))
	for i, id := range ids {
		channels[i] = channel(id)
	}
	b, err := json.Marshal(map[string]any{"channels": channels, "data": map[string]string{"kind": "im_changed"}})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.URL+"/api/broadcast", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", g.Key)
	resp, err := g.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("IM gateway HTTP %d", resp.StatusCode)
	}
	var result struct {
		Error  json.RawMessage
		Result struct {
			Responses []struct{ Error json.RawMessage }
		}
	}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}
	if len(result.Error) > 0 && string(result.Error) != "null" {
		return errors.New("IM gateway rejected broadcast")
	}
	for _, r := range result.Result.Responses {
		if len(r.Error) > 0 && string(r.Error) != "null" {
			return errors.New("IM gateway rejected a channel")
		}
	}
	return nil
}
func (s *Store) ident() Queryer {
	if s.Identity != nil {
		return s.Identity
	}
	return s.DB
}
func (s *Store) recipients(ctx context.Context, c Conversation) ([]int64, error) {
	ids := map[int64]bool{}
	if c.Kind == "direct" {
		ids[c.a.Int64] = true
		ids[c.b.Int64] = true
	} else {
		var rows *sql.Rows
		var err error
		switch c.Kind {
		case "department", "team":
			field := "department_id"
			if c.Kind == "team" {
				field = "team_id"
			}
			rows, err = s.ident().QueryContext(ctx, "SELECT id FROM users WHERE status='active' AND "+field+"=?", c.scope)
		case "shop":
			rows, err = s.DB.QueryContext(ctx, "SELECT user_id FROM im_online WHERE expires_at>UTC_TIMESTAMP(6)")
		case "group":
			rows, err = s.DB.QueryContext(ctx, "SELECT user_id FROM im_group_members WHERE conversation_id=?", c.ID)
		}
		if err != nil {
			return nil, err
		}
		if rows != nil {
			if err = scanIDs(rows, ids); err != nil {
				return nil, err
			}
		}
		rows, err = s.DB.QueryContext(ctx, "SELECT user_id FROM im_invitations WHERE conversation_id=? AND expires_at>UTC_TIMESTAMP(6)", c.ID)
		if err != nil {
			return nil, err
		}
		if err = scanIDs(rows, ids); err != nil {
			return nil, err
		}
	}
	out := []int64{}
	for id := range ids {
		if id <= 0 {
			continue
		}
		u, err := user(ctx, s.ident(), id, false)
		if errors.Is(err, ErrDenied) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if _, err = s.access(ctx, s.DB, c, u, nil); errors.Is(err, ErrDenied) {
			continue
		} else if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}
func scanIDs(rows *sql.Rows, out map[int64]bool) error {
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		out[id] = true
	}
	return rows.Err()
}

// The OA IM process is the only outbox worker. Even if it crashes after
// publication, another delivery is harmless because hints carry no content.
func (s *Store) PublishNext(ctx context.Context, g Gateway) (bool, error) {
	var id, cid int64
	var attempts int
	err := s.DB.QueryRowContext(ctx, "SELECT id,conversation_id,attempts FROM im_outbox WHERE ready_at<=UTC_TIMESTAMP(6) ORDER BY id LIMIT 1").Scan(&id, &cid, &attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	c, err := lookup(ctx, s.DB, cid, false)
	if err == nil {
		var users []int64
		users, err = s.recipients(ctx, c)
		if err == nil {
			err = g.Hint(ctx, users)
		}
	}
	if err == nil {
		_, err = s.DB.ExecContext(ctx, "DELETE FROM im_outbox WHERE id=?", id)
		return true, err
	}
	delay := 1 << min(attempts, 8)
	_, retryErr := s.DB.ExecContext(ctx, "UPDATE im_outbox SET attempts=attempts+1,ready_at=? WHERE id=?", time.Now().UTC().Add(time.Duration(delay)*time.Second), id)
	return false, errors.Join(err, retryErr)
}
