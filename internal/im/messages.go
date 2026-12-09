package im

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type MessageInput struct {
	Key       string `json:"client_msg_id"`
	Body      string `json:"body"`
	ReplyTo   int64  `json:"reply_to_seq,omitempty"`
	ForwardID int64  `json:"forward_conversation_id,omitempty"`
	ForwardAt int64  `json:"forward_seq,omitempty"`
	Asset     int64  `json:"asset_id,omitempty"`
	AssetName string `json:"asset_name,omitempty"`
	ChatFile  int64  `json:"chat_file_id,omitempty"`
	CardKind  string `json:"card_kind,omitempty"`
	CardID    string `json:"card_id,omitempty"`
	CardTitle string `json:"card_title,omitempty"`
}

const messageColumns = `m.seq,m.sender_id,m.sender_name,m.client_msg_id,m.body,m.created_at,
 COALESCE(d.reply_to,0),COALESCE(d.forwarded_from,''),COALESCE(d.asset_id,0),COALESCE(d.asset_name,''),d.edited_at,COALESCE(d.revoked,0),COALESCE(p.chat_file_id,0),COALESCE(p.card_kind,''),COALESCE(p.card_id,''),COALESCE(p.card_title,'')`

const messageTables = ` im_messages m LEFT JOIN im_message_details d ON d.conversation_id=m.conversation_id AND d.message_seq=m.seq LEFT JOIN im_message_payloads p ON p.conversation_id=m.conversation_id AND p.message_seq=m.seq `

type scanner interface{ Scan(...any) error }

func readMessage(r scanner, m *Message, extra ...any) error {
	return r.Scan(append([]any{&m.Seq, &m.Sender, &m.Name, &m.Key, &m.Body, &m.Created, &m.ReplyTo, &m.Forwarded, &m.Asset, &m.AssetName, &m.Edited, &m.Revoked, &m.ChatFile, &m.CardKind, &m.CardID, &m.CardTitle}, extra...)...)
}

func messageBySeq(ctx context.Context, q Queryer, c Conversation, seq int64) (Message, error) {
	if seq < c.First {
		return Message{}, ErrDenied
	}
	var m Message
	err := readMessage(q.QueryRowContext(ctx, "SELECT "+messageColumns+" FROM "+messageTables+
		" WHERE m.conversation_id=? AND m.seq=? AND m.created_at>=UTC_TIMESTAMP(6)-INTERVAL 2 YEAR", c.ID, seq), &m)
	if errors.Is(err, sql.ErrNoRows) {
		return Message{}, ErrDenied
	}
	return m, err
}

func (s *Store) Send(ctx context.Context, cid, actor int64, key, body string) (Message, error) {
	return s.SendContent(ctx, cid, actor, MessageInput{Key: key, Body: body})
}

func (s *Store) SendContent(ctx context.Context, cid, actor int64, input MessageInput) (Message, error) {
	input.Body = strings.TrimSpace(input.Body)
	input.AssetName = strings.TrimSpace(input.AssetName)
	parsed, err := uuid.Parse(input.Key)
	forward := input.ForwardID > 0 && input.ForwardAt > 0
	hasCard := input.CardKind != ""
	if hasCard {
		if (input.CardKind != "task" && input.CardKind != "sku" && input.CardKind != "expense") ||
			strings.TrimSpace(input.CardID) == "" || len(input.CardID) > 120 || utf8.RuneCountInString(input.CardTitle) > 255 ||
			input.ChatFile != 0 || input.Asset != 0 {
			return Message{}, ErrInvalid
		}
	} else if input.CardID != "" || input.CardTitle != "" {
		return Message{}, ErrInvalid
	}
	if input.ChatFile < 0 || input.ChatFile != 0 && input.Asset != 0 {
		return Message{}, ErrInvalid
	}
	if err != nil || parsed.String() != input.Key || len(input.Body) > 12000 ||
		input.ReplyTo < 0 || input.Asset < 0 || (input.Asset != 0) != (input.AssetName != "") ||
		utf8.RuneCountInString(input.AssetName) > 255 || (input.ForwardID != 0 || input.ForwardAt != 0) && !forward ||
		(forward && (input.Body != "" || input.Asset != 0 || input.ChatFile != 0 || hasCard || input.ReplyTo != 0)) || (!forward && !hasCard && input.Asset == 0 && input.ChatFile == 0 && input.Body == "") {
		return Message{}, ErrInvalid
	}
	content, _ := json.Marshal(input)
	digest := sha256.Sum256(content)

	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return Message{}, err
	}
	defer tx.Rollback()
	identity := s.ident()
	if s.Identity == nil {
		identity = tx
	}
	u, err := user(ctx, identity, actor, s.Identity == nil)
	if err != nil {
		return Message{}, err
	}
	c, err := s.lockAccessible(ctx, tx, cid, u)
	if err != nil {
		return Message{}, err
	}
	var existing Message
	var savedDigest []byte
	err = readMessage(tx.QueryRowContext(ctx, "SELECT "+messageColumns+",d.request_hash FROM "+messageTables+
		" WHERE m.conversation_id=? AND m.sender_id=? AND m.client_msg_id=? AND m.seq>=? AND m.created_at>=UTC_TIMESTAMP(6)-INTERVAL 2 YEAR",
		cid, actor, input.Key, c.First), &existing, &savedDigest)
	if err == nil {
		legacyMatch := len(savedDigest) == 0 && !forward && !hasCard && input.Asset == 0 && input.ChatFile == 0 && input.ReplyTo == 0 && existing.Body == input.Body
		if !legacyMatch && string(digest[:]) != string(savedDigest) {
			return Message{}, ErrConflict
		}
		return existing, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Message{}, err
	}
	if c.ReadOnly {
		return Message{}, ErrDenied
	}

	m := Message{Seq: c.Last + 1, Sender: actor, Name: u.Name, Key: input.Key, Body: input.Body,
		ReplyTo: input.ReplyTo, Asset: input.Asset, AssetName: input.AssetName, ChatFile: input.ChatFile,
		CardKind: input.CardKind, CardID: input.CardID, CardTitle: input.CardTitle, Created: time.Now().UTC().Truncate(time.Microsecond)}
	if input.ChatFile > 0 {
		f, err := getChatFile(ctx, tx, input.ChatFile)
		if err != nil {
			return Message{}, err
		}
		if f.Conversation != cid || f.Uploader != actor {
			return Message{}, ErrDenied
		}
		m.AssetName = f.Name
	}
	if input.ReplyTo > 0 {
		src, err := messageBySeq(ctx, tx, c, input.ReplyTo)
		if err != nil {
			return Message{}, err
		}
		if src.Revoked {
			return Message{}, ErrDenied
		}
	}
	if forward {
		source, err := lookup(ctx, tx, input.ForwardID, false)
		if err != nil {
			return Message{}, err
		}
		source, err = s.access(ctx, tx, source, u, nil)
		if err != nil {
			return Message{}, err
		}
		src, err := messageBySeq(ctx, tx, source, input.ForwardAt)
		if err != nil {
			return Message{}, err
		}
		if src.Revoked {
			return Message{}, ErrDenied
		}
		m.Body, m.Asset, m.AssetName, m.ChatFile = src.Body, src.Asset, src.AssetName, src.ChatFile
		m.CardKind, m.CardID, m.CardTitle = src.CardKind, src.CardID, src.CardTitle
		m.Forwarded = src.Name
		if src.Forwarded != "" {
			m.Forwarded = src.Forwarded
		}
	}

	if _, err = tx.ExecContext(ctx, `INSERT INTO im_messages(conversation_id,seq,sender_id,sender_name,client_msg_id,body,created_at)
 VALUES(?,?,?,?,?,?,?)`, cid, m.Seq, actor, m.Name, m.Key, m.Body, m.Created); err != nil {
		return Message{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO im_message_details(conversation_id,message_seq,request_hash,reply_to,forwarded_from,asset_id,asset_name)
 VALUES(?,?,?,?,?,?,?)`, cid, m.Seq, digest[:], m.ReplyTo, m.Forwarded, m.Asset, m.AssetName); err != nil {
		return Message{}, err
	}
	if m.ChatFile > 0 || m.CardKind != "" {
		if _, err = tx.ExecContext(ctx, `INSERT INTO im_message_payloads(conversation_id,message_seq,chat_file_id,card_kind,card_id,card_title)
 VALUES(?,?,?,?,?,?)`, cid, m.Seq, m.ChatFile, m.CardKind, m.CardID, m.CardTitle); err != nil {
			return Message{}, err
		}
	}
	if err = advance(ctx, tx, cid, m.Seq); err != nil {
		return Message{}, err
	}
	return m, tx.Commit()
}

func (s *Store) lockAccessible(ctx context.Context, tx *sql.Tx, cid int64, u User) (Conversation, error) {
	c, err := lookup(ctx, tx, cid, true)
	if err != nil {
		return c, err
	}
	return s.access(ctx, tx, c, u, nil)
}

func advance(ctx context.Context, tx *sql.Tx, cid, seq int64) error {
	if _, err := tx.ExecContext(ctx, "UPDATE im_conversations SET last_seq=? WHERE id=?", seq, cid); err != nil {
		return err
	}
	return enqueue(ctx, tx, cid)
}

func (s *Store) ChangeMessage(ctx context.Context, cid, actor, seq int64, body *string) error {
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
	m, err := messageBySeq(ctx, tx, c, seq)
	if err != nil {
		return err
	}
	if c.ReadOnly || (m.Sender != actor && (body != nil || (c.Kind != "group" || !c.CanInvite))) {
		return ErrDenied
	}
	remove := body == nil
	if m.Revoked {
		if remove {
			return nil
		}
		return ErrDenied
	}
	text := ""
	if !remove {
		text = strings.TrimSpace(*body)
		if len(text) > 12000 || (text == "" && m.Asset == 0 && m.ChatFile == 0 && m.CardKind == "") {
			return ErrInvalid
		}
		if text == m.Body {
			return nil
		}
	}
	old, _ := json.Marshal(MessageInput{Key: m.Key, Body: m.Body})
	digest := sha256.Sum256(old)
	if _, err = tx.ExecContext(ctx, `INSERT INTO im_message_details(conversation_id,message_seq,request_hash,edited_at,revoked)
VALUES(?,?,?,UTC_TIMESTAMP(6),?) ON DUPLICATE KEY UPDATE edited_at=VALUES(edited_at),revoked=VALUES(revoked)`,
		cid, seq, digest[:], remove); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE im_messages SET body=? WHERE conversation_id=? AND seq=?", text, cid, seq); err != nil {
		return err
	}
	if remove {
		if _, err = tx.ExecContext(ctx, "DELETE FROM im_message_payloads WHERE conversation_id=? AND message_seq=?", cid, seq); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE im_message_details SET asset_id=0,asset_name='',reply_to=0,forwarded_from=''
 WHERE conversation_id=? AND message_seq=?`, cid, seq); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM im_pinned_messages WHERE conversation_id=? AND message_seq=?", cid, seq); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO im_message_changes(conversation_id,seq,message_seq,created_at) VALUES(?,?,?,UTC_TIMESTAMP(6))", cid, c.Last+1, seq); err != nil {
		return err
	}
	if err = advance(ctx, tx, cid, c.Last+1); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Messages(ctx context.Context, cid, actor, after int64, q string) (Page, error) {
	c, err := s.open(ctx, cid, actor)
	if err != nil {
		return Page{}, err
	}
	out := Page{Messages: []Message{}, First: c.First, Last: c.Last, Next: after}
	if err = s.DB.QueryRowContext(ctx, `SELECT COALESCE(MIN(seq),?) FROM im_messages
WHERE conversation_id=? AND seq>=? AND seq<=? AND created_at>=UTC_TIMESTAMP(6)-INTERVAL 2 YEAR`,
		c.Last+1, cid, c.First, c.Last).Scan(&out.First); err != nil {
		return out, err
	}
	var rows *sql.Rows
	if q != "" {
		rows, err = s.DB.QueryContext(ctx, "SELECT "+messageColumns+",m.seq FROM "+messageTables+`
WHERE m.conversation_id=? AND m.seq>? AND m.seq>=? AND m.seq<=?
AND m.created_at>=UTC_TIMESTAMP(6)-INTERVAL 2 YEAR AND COALESCE(d.revoked,0)=0
AND (LOCATE(?,m.body)>0 OR LOCATE(?,m.sender_name)>0 OR LOCATE(?,d.asset_name)>0 OR LOCATE(?,p.card_title)>0) ORDER BY m.seq LIMIT 101`, cid, after, out.First, c.Last, q, q, q, q)
	} else {
		rows, err = s.DB.QueryContext(ctx, "SELECT "+messageColumns+",GREATEST(m.seq,COALESCE(e.changed,0)) AS cursor_seq FROM "+messageTables+`
LEFT JOIN (
 SELECT message_seq,MAX(seq) AS changed FROM im_message_changes WHERE conversation_id=? AND seq>? AND seq<=? GROUP BY message_seq
) e ON e.message_seq=m.seq
WHERE m.conversation_id=? AND m.seq>=? AND m.seq<=? AND m.created_at>=UTC_TIMESTAMP(6)-INTERVAL 2 YEAR
AND (m.seq>? OR e.changed IS NOT NULL) ORDER BY cursor_seq LIMIT 101`, cid, after, c.Last, cid, out.First, c.Last, after)
	}
	if err != nil {
		return out, err
	}
	defer rows.Close()
	index := map[int64]int{}
	consumed := 0
	for rows.Next() {
		var m Message
		var cursor int64
		if err = readMessage(rows, &m, &cursor); err != nil {
			return out, err
		}
		if consumed == 100 {
			out.More = true
			break
		}
		consumed++
		if m.ReplyTo < out.First {
			m.ReplyTo = 0
		}
		if i, ok := index[m.Seq]; ok {
			out.Messages[i] = m
		} else {
			index[m.Seq] = len(out.Messages)
			out.Messages = append(out.Messages, m)
		}
		out.Next = cursor
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	if !out.More && q == "" {
		out.Next = max(out.Next, c.Last)
	}
	return out, nil
}

func (s *Store) SharedAssets(ctx context.Context, cid, actor, before int64) ([]Message, error) {
	c, err := s.open(ctx, cid, actor)
	if err != nil {
		return nil, err
	}
	if before <= 0 {
		before = c.Last + 1
	}
	rows, err := s.DB.QueryContext(ctx, "SELECT "+messageColumns+" FROM "+messageTables+`
WHERE m.conversation_id=? AND m.seq>=? AND m.seq<? AND m.created_at>=UTC_TIMESTAMP(6)-INTERVAL 2 YEAR
AND (d.asset_id>0 OR p.chat_file_id>0) AND d.revoked=0 ORDER BY m.seq DESC LIMIT 50`, cid, c.First, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Message{}
	for rows.Next() {
		var m Message
		if err := readMessage(rows, &m); err != nil {
			return nil, err
		}
		if m.ReplyTo < c.First {
			m.ReplyTo = 0
		}
		result = append(result, m)
	}
	return result, rows.Err()
}
