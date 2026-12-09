package im

import (
	"context"
	"database/sql"
)

type ConversationState struct {
	Read   int64 `json:"read_seq,omitempty"`
	Pinned *bool `json:"pinned,omitempty"`
	Muted  *bool `json:"muted,omitempty"`
}

func (s *Store) conversationState(ctx context.Context, c *Conversation, actor int64) error {
	rows, err := s.DB.QueryContext(ctx, `SELECT user_id,read_seq,pinned,muted FROM im_conversation_state
 WHERE conversation_id=? AND user_id IN (?,?)`, c.ID, actor, c.Peer)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var userID, read int64
		var pinned, muted bool
		if err := rows.Scan(&userID, &read, &pinned, &muted); err != nil {
			return err
		}
		if userID == actor {
			c.Read, c.Pinned, c.Muted = read, pinned, muted
		} else {
			c.PeerRead = read
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	return s.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(p.message_seq),0) FROM im_pinned_messages p JOIN im_messages m
 ON m.conversation_id=p.conversation_id AND m.seq=p.message_seq
 WHERE p.conversation_id=? AND m.seq>=? AND m.created_at>=UTC_TIMESTAMP(6)-INTERVAL 2 YEAR`, c.ID, c.First).Scan(&c.PinSeq)
}

func (s *Store) SetState(ctx context.Context, cid, actor int64, req ConversationState) error {
	if req.Read < 0 || (req.Read == 0 && req.Pinned == nil && req.Muted == nil) {
		return ErrInvalid
	}
	u, err := user(ctx, s.ident(), actor, false)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	c, err := s.lockAccessible(ctx, tx, cid, u)
	if err != nil {
		return err
	}
	if req.Read > c.Last {
		return ErrInvalid
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO im_conversation_state(conversation_id,user_id,read_seq,pinned,muted)
VALUES(?,?,?,COALESCE(?,0),COALESCE(?,0)) ON DUPLICATE KEY UPDATE
 read_seq=GREATEST(read_seq,VALUES(read_seq)),pinned=COALESCE(?,pinned),muted=COALESCE(?,muted)`,
		cid, actor, req.Read, req.Pinned, req.Muted, req.Pinned, req.Muted)
	if err != nil {
		return err
	}
	if c.Kind == "direct" && req.Read > 0 {
		if err = enqueue(ctx, tx, cid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) PinMessage(ctx context.Context, cid, actor, seq int64) error {
	if seq < 0 {
		return ErrInvalid
	}
	u, err := user(ctx, s.ident(), actor, false)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	c, err := s.lockAccessible(ctx, tx, cid, u)
	if err != nil {
		return err
	}
	allowed := c.Kind == "direct" || c.Kind == "group" && c.CanInvite
	if c.Kind != "group" && c.Kind != "direct" && s.Manages != nil {
		allowed, err = s.Manages(ctx, c.Kind, c.scope, actor)
		if err != nil {
			return err
		}
	}
	if !allowed || c.ReadOnly {
		return ErrDenied
	}
	if seq == 0 {
		_, err = tx.ExecContext(ctx, "DELETE FROM im_pinned_messages WHERE conversation_id=?", cid)
	} else {
		m, e := messageBySeq(ctx, tx, c, seq)
		if e != nil {
			return e
		}
		if m.Revoked {
			return ErrDenied
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO im_pinned_messages(conversation_id,message_seq) VALUES(?,?) ON DUPLICATE KEY UPDATE message_seq=VALUES(message_seq)", cid, seq)
	}
	if err != nil {
		return err
	}
	if err = enqueue(ctx, tx, cid); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) OneMessage(ctx context.Context, cid, actor, seq int64) (Message, error) {
	if seq <= 0 {
		return Message{}, ErrInvalid
	}
	c, err := s.open(ctx, cid, actor)
	if err != nil {
		return Message{}, err
	}
	m, err := messageBySeq(ctx, s.DB, c, seq)
	if m.ReplyTo < c.First {
		m.ReplyTo = 0
	}
	return m, err
}
