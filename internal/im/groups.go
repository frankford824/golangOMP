package im

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

const maxGroupMembers = 100

type GroupMember struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func groupName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 60 || strings.ContainsAny(name, "\r\n\t") {
		return "", ErrInvalid
	}
	return name, nil
}

func (s *Store) CreateGroup(ctx context.Context, actor int64, key, name string, initial []int64) (Conversation, error) {
	name, err := groupName(name)
	parsed, keyErr := uuid.Parse(key)
	if err != nil || keyErr != nil || parsed.String() != key || len(initial) == 0 || len(initial) >= maxGroupMembers {
		return Conversation{}, ErrInvalid
	}
	ids := map[int64]bool{actor: true}
	for _, id := range initial {
		if id <= 0 || id == actor {
			return Conversation{}, ErrInvalid
		}
		ids[id] = true
	}
	members := make([]int64, 0, len(ids))
	for id := range ids {
		peer, err := user(ctx, s.ident(), id, false)
		if err != nil {
			return Conversation{}, err
		}
		if peer.Status != "active" {
			return Conversation{}, ErrDenied
		}
		members = append(members, id)
	}
	sort.Slice(members, func(i, j int) bool { return members[i] < members[j] })
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Conversation{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT INTO im_conversations(channel_key,kind) VALUES(CONCAT('group:',?,':',?),'group')
ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(id)`, actor, key)
	if err != nil {
		return Conversation{}, err
	}
	cid, err := res.LastInsertId()
	if err != nil {
		return Conversation{}, err
	}
	var exists int
	err = tx.QueryRowContext(ctx, "SELECT 1 FROM im_groups WHERE conversation_id=?", cid).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err = tx.ExecContext(ctx, "INSERT INTO im_groups(conversation_id,name,owner_id) VALUES(?,?,?)", cid, name, actor); err != nil {
			return Conversation{}, err
		}
		for _, id := range members {
			if _, err = tx.ExecContext(ctx, "INSERT INTO im_group_members(conversation_id,user_id,history_start_seq) VALUES(?,?,1)", cid, id); err != nil {
				return Conversation{}, err
			}
		}
		if err = enqueue(ctx, tx, cid); err != nil {
			return Conversation{}, err
		}
	} else if err != nil {
		return Conversation{}, err
	}
	if err = tx.Commit(); err != nil {
		return Conversation{}, err
	}
	return s.open(ctx, cid, actor)
}

func (s *Store) groupAccess(ctx context.Context, q Queryer, c Conversation, actor int64) (Conversation, error) {
	var owner int64
	var admin bool
	err := q.QueryRowContext(ctx, `SELECT g.name,g.owner_id,m.history_start_seq,m.is_admin FROM im_groups g
JOIN im_group_members m ON m.conversation_id=g.conversation_id WHERE g.conversation_id=? AND m.user_id=?`, c.ID, actor).
		Scan(&c.Name, &owner, &c.First, &admin)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrDenied
	}
	c.Role = "member"
	if actor == owner {
		c.Role = "owner"
	} else if admin {
		c.Role = "admin"
	}
	c.CanInvite = c.Role != "member"
	return c, err
}

func (s *Store) GroupMembers(ctx context.Context, cid, actor int64) ([]GroupMember, error) {
	c, err := s.open(ctx, cid, actor)
	if err != nil {
		return nil, err
	}
	if c.Kind != "group" {
		return nil, ErrDenied
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT m.user_id,m.is_admin,g.owner_id FROM im_group_members m
JOIN im_groups g ON g.conversation_id=m.conversation_id WHERE m.conversation_id=? ORDER BY (m.user_id=g.owner_id) DESC,m.is_admin DESC,m.user_id`, cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []GroupMember{}
	for rows.Next() {
		var member GroupMember
		var owner int64
		var admin bool
		if err = rows.Scan(&member.ID, &admin, &owner); err != nil {
			return nil, err
		}
		member.Role = "member"
		if member.ID == owner {
			member.Role = "owner"
		} else if admin {
			member.Role = "admin"
		}
		out = append(out, member)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range out {
		u, e := user(ctx, s.ident(), out[i].ID, false)
		if errors.Is(e, ErrDenied) {
			out[i].Name = "已停用同事"
			continue
		}
		if e != nil {
			return nil, e
		}
		out[i].Name = u.Name
	}
	return out, nil
}

type GroupUpdate struct {
	Action string `json:"action"`
	Peer   int64  `json:"peer_id"`
	Name   string `json:"name"`
}

func (s *Store) UpdateGroup(ctx context.Context, cid, actor int64, req GroupUpdate) error {
	var peer User
	var err error
	if req.Action == "add" || req.Action == "transfer" || req.Action == "promote" {
		peer, err = user(ctx, s.ident(), req.Peer, false)
		if err != nil {
			return err
		}
		if peer.Status != "active" {
			return ErrDenied
		}
	}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	c, err := lookup(ctx, tx, cid, true)
	if err != nil {
		return err
	}
	if c.Kind != "group" {
		return ErrDenied
	}
	c, err = s.groupAccess(ctx, tx, c, actor)
	if err != nil {
		return err
	}
	if req.Action != "leave" && !c.CanInvite {
		return ErrDenied
	}
	switch req.Action {
	case "rename":
		name, e := groupName(req.Name)
		if e != nil {
			return e
		}
		_, err = tx.ExecContext(ctx, "UPDATE im_groups SET name=? WHERE conversation_id=?", name, cid)
	case "add":
		var current int
		if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM im_group_members WHERE conversation_id=?", cid).Scan(&current); err != nil {
			return err
		}
		if current >= maxGroupMembers {
			if _, err = s.groupAccess(ctx, tx, c, peer.ID); err == nil {
				return nil
			}
			return ErrInvalid
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO im_group_members(conversation_id,user_id,history_start_seq) VALUES(?,?,?)
ON DUPLICATE KEY UPDATE user_id=im_group_members.user_id`, cid, peer.ID, c.Last+1)
	case "remove", "leave":
		target := req.Peer
		if req.Action == "leave" {
			target = actor
		}
		member, e := s.groupAccess(ctx, tx, c, target)
		if e != nil {
			return e
		}
		if member.Role == "owner" || (target != actor && member.Role == "admin" && c.Role != "owner") {
			return ErrDenied
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM im_group_members WHERE conversation_id=? AND user_id=?", cid, target)
		if err == nil {
			_, err = tx.ExecContext(ctx, "DELETE FROM im_conversation_state WHERE conversation_id=? AND user_id=?", cid, target)
		}
	case "promote", "demote", "transfer":
		if c.Role != "owner" || req.Peer == actor {
			return ErrDenied
		}
		if _, err = s.groupAccess(ctx, tx, c, req.Peer); err != nil {
			return err
		}
		if req.Action == "transfer" {
			_, err = tx.ExecContext(ctx, "UPDATE im_groups SET owner_id=? WHERE conversation_id=?", req.Peer, cid)
		} else {
			_, err = tx.ExecContext(ctx, "UPDATE im_group_members SET is_admin=? WHERE conversation_id=? AND user_id=?", req.Action == "promote", cid, req.Peer)
		}
	default:
		return ErrInvalid
	}
	if err != nil {
		return err
	}
	if err = enqueue(ctx, tx, cid); err != nil {
		return err
	}
	return tx.Commit()
}

func enqueue(ctx context.Context, tx *sql.Tx, cid int64) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO im_outbox(conversation_id,created_at,ready_at) VALUES(?,UTC_TIMESTAMP(6),UTC_TIMESTAMP(6))", cid)
	return err
}
