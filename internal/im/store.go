package im

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"
)

var (
	ErrDenied   = errors.New("当前账号没有此会话权限")
	ErrInvalid  = errors.New("消息或会话参数无效")
	ErrConflict = errors.New("同一发送编号已用于其他内容")
)

type Queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type User struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Department int64  `json:"-"`
	Team       int64  `json:"-"`
	Employee   *int   `json:"-"`
}
type Conversation struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	First     int64  `json:"first_seq"`
	Last      int64  `json:"last_seq"`
	ReadOnly  bool   `json:"read_only"`
	CanInvite bool   `json:"can_invite"`
	Role      string `json:"role,omitempty"`
	Peer      int64  `json:"peer_id,omitempty"`
	Read      int64  `json:"read_seq"`
	PeerRead  int64  `json:"peer_read_seq"`
	Pinned    bool   `json:"pinned"`
	Muted     bool   `json:"muted"`
	PinSeq    int64  `json:"pinned_message_seq"`
	scope     string
	a, b      sql.NullInt64
}
type Message struct {
	Seq       int64      `json:"seq"`
	Sender    int64      `json:"sender_id"`
	Name      string     `json:"sender_name"`
	Key       string     `json:"client_msg_id"`
	Body      string     `json:"body"`
	Created   time.Time  `json:"created_at"`
	ReplyTo   int64      `json:"reply_to_seq,omitempty"`
	Forwarded string     `json:"forwarded_from,omitempty"`
	Asset     int64      `json:"asset_id,omitempty"`
	AssetName string     `json:"asset_name,omitempty"`
	Edited    *time.Time `json:"edited_at,omitempty"`
	Revoked   bool       `json:"revoked,omitempty"`
	ChatFile  int64      `json:"chat_file_id,omitempty"`
	CardKind  string     `json:"card_kind,omitempty"`
	CardID    string     `json:"card_id,omitempty"`
	CardTitle string     `json:"card_title,omitempty"`
}
type Page struct {
	Messages []Message `json:"messages"`
	First    int64     `json:"first_seq"`
	Last     int64     `json:"last_seq"`
	Next     int64     `json:"next_seq"`
	More     bool      `json:"has_more"`
}
type ShopRoster func(context.Context, User) (map[string]string, error)
type ChannelManager func(context.Context, string, string, int64) (bool, error)
type Store struct {
	Files    FileStorage
	DB       *sql.DB
	Identity Queryer
	Shops    ShopRoster
	Manages  ChannelManager
}

func user(ctx context.Context, q Queryer, id int64, lock bool) (User, error) {
	var u User
	stmt := "SELECT id,display_name,status,COALESCE(department_id,0),COALESCE(team_id,0),employee_no FROM users WHERE id=?"
	if lock {
		stmt += " FOR SHARE"
	}
	err := q.QueryRowContext(ctx, stmt, id).Scan(&u.ID, &u.Name, &u.Status, &u.Department, &u.Team, &u.Employee)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrDenied
	}
	return u, err
}
func lookup(ctx context.Context, q Queryer, id int64, lock bool) (Conversation, error) {
	var c Conversation
	stmt := "SELECT id,kind,scope_id,direct_a,direct_b,last_seq FROM im_conversations WHERE id=?"
	if lock {
		stmt += " FOR UPDATE"
	}
	err := q.QueryRowContext(ctx, stmt, id).Scan(&c.ID, &c.Kind, &c.scope, &c.a, &c.b, &c.Last)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrDenied
	}
	return c, err
}
func (s *Store) access(ctx context.Context, q Queryer, c Conversation, u User, shops map[string]string) (Conversation, error) {
	identity := q
	if s.Identity != nil {
		identity = s.Identity
	}

	if u.Status != "active" {
		return c, ErrDenied
	}
	c.First = 1
	switch c.Kind {
	case "direct":
		if u.ID != c.a.Int64 && u.ID != c.b.Int64 {
			return c, ErrDenied
		}
		other := c.a.Int64
		if other == u.ID {
			other = c.b.Int64
		}
		c.Peer = other
		p, err := user(ctx, identity, other, false)
		if errors.Is(err, ErrDenied) {
			c.Name = "已停用同事"
			c.ReadOnly = true
			return c, nil
		}
		if err != nil {
			return c, err
		}
		c.Name = p.Name
		c.ReadOnly = p.Status != "active"
		return c, nil
	case "group":
		return s.groupAccess(ctx, q, c, u.ID)
	case "department", "team", "shop":
	default:
		return c, ErrDenied
	}
	var member bool
	switch c.Kind {
	case "department", "team":
		table := "org_departments"
		belongs := u.Department
		if c.Kind == "team" {
			table = "org_teams"
			belongs = u.Team
		}
		err := identity.QueryRowContext(ctx, "SELECT name FROM "+table+" WHERE id=? AND enabled=1", c.scope).Scan(&c.Name)
		if errors.Is(err, sql.ErrNoRows) {
			return c, ErrDenied
		}
		if err != nil {
			return c, err
		}
		member = strconv.FormatInt(belongs, 10) == c.scope
	case "shop":
		if shops == nil && s.Shops != nil {
			var err error
			shops, err = s.Shops(ctx, u)
			if err != nil {
				return c, err
			}
		}
		c.Name, member = shops[c.scope]
		if c.Name == "" {
			c.Name = "店铺 " + c.scope
		}
	}
	if !member {
		err := q.QueryRowContext(ctx, "SELECT history_start_seq FROM im_invitations WHERE conversation_id=? AND user_id=? AND expires_at>UTC_TIMESTAMP(6)", c.ID, u.ID).Scan(&c.First)
		if errors.Is(err, sql.ErrNoRows) {
			return c, ErrDenied
		}
		if err != nil {
			return c, err
		}
	}
	return c, nil
}
func (s *Store) ensure(ctx context.Context, kind, scope string, a, b any) (int64, error) {
	key := kind + ":" + scope
	r, err := s.DB.ExecContext(ctx, "INSERT INTO im_conversations(channel_key,kind,scope_id,direct_a,direct_b) VALUES(?,?,?,?,?) ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(id)", key, kind, scope, a, b)
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}
func (s *Store) List(ctx context.Context, id int64) ([]Conversation, error) {
	u, err := user(ctx, s.ident(), id, false)
	if err != nil {
		return nil, err
	}
	if u.Status != "active" {
		return nil, ErrDenied
	}
	ids := map[int64]bool{}
	for kind, v := range map[string]int64{"department": u.Department, "team": u.Team} {
		if v > 0 {
			cid, e := s.ensure(ctx, kind, strconv.FormatInt(v, 10), nil, nil)
			if e != nil {
				return nil, e
			}
			ids[cid] = true
		}
	}
	var shops map[string]string
	if s.Shops != nil {
		shops, err = s.Shops(ctx, u)
		if err != nil {
			return nil, err
		}
		for key := range shops {
			cid, e := s.ensure(ctx, "shop", key, nil, nil)
			if e != nil {
				return nil, e
			}
			ids[cid] = true
		}
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id FROM im_conversations WHERE direct_a=? OR direct_b=?
 UNION SELECT conversation_id FROM im_invitations WHERE user_id=? AND expires_at>UTC_TIMESTAMP(6)
 UNION SELECT conversation_id FROM im_group_members WHERE user_id=?`, id, id, id, id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var cid int64
		if err = rows.Scan(&cid); err != nil {
			rows.Close()
			return nil, err
		}
		ids[cid] = true
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	result := make([]Conversation, 0, len(ids))
	for cid := range ids {
		c, err := lookup(ctx, s.DB, cid, false)
		if errors.Is(err, ErrDenied) {
			continue
		}
		if err != nil {
			return nil, err
		}
		c, err = s.access(ctx, s.DB, c, u, shops)
		if errors.Is(err, ErrDenied) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if c.Kind != "direct" && c.Kind != "group" && s.Manages != nil {
			c.CanInvite, err = s.Manages(ctx, c.Kind, c.scope, u.ID)
			if err != nil {
				return nil, err
			}
		}
		if err = s.conversationState(ctx, &c, id); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Kind == result[j].Kind {
			return result[i].ID < result[j].ID
		}
		return result[i].Kind < result[j].Kind
	})
	return result, nil
}
func (s *Store) Direct(ctx context.Context, id, peer int64) (Conversation, error) {
	if peer <= 0 || peer == id {
		return Conversation{}, ErrInvalid
	}
	other, err := user(ctx, s.ident(), peer, false)
	if err != nil {
		return Conversation{}, err
	}
	if other.Status != "active" {
		return Conversation{}, ErrDenied
	}
	a, b := id, peer
	if a > b {
		a, b = b, a
	}
	cid, err := s.ensure(ctx, "direct", fmt.Sprintf("%d:%d", a, b), a, b)
	if err != nil {
		return Conversation{}, err
	}
	return s.open(ctx, cid, id)
}
func (s *Store) open(ctx context.Context, cid, id int64) (Conversation, error) {
	u, err := user(ctx, s.ident(), id, false)
	if err != nil {
		return Conversation{}, err
	}
	c, err := lookup(ctx, s.DB, cid, false)
	if err != nil {
		return c, err
	}
	return s.access(ctx, s.DB, c, u, nil)
}
func (s *Store) Directory(ctx context.Context, q string) ([]User, error) {
	rows, err := s.ident().QueryContext(ctx, `SELECT id,display_name,status FROM users WHERE status='active' AND LOCATE(?,display_name)>0 ORDER BY display_name,id LIMIT 30`, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		var u User
		if err = rows.Scan(&u.ID, &u.Name, &u.Status); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
func (s *Store) Invite(ctx context.Context, cid, id, peer, from int64, expires time.Time, revoke bool) error {
	if id == peer || peer <= 0 {
		return ErrInvalid
	}
	c, err := s.open(ctx, cid, id)
	if err != nil {
		return err
	}
	if c.Kind == "direct" || c.Kind == "group" || s.Manages == nil {
		return ErrDenied
	}
	allowed, err := s.Manages(ctx, c.Kind, c.scope, id)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrDenied
	}
	if revoke {
		_, err = s.DB.ExecContext(ctx, "DELETE FROM im_invitations WHERE conversation_id=? AND user_id=?", cid, peer)
		return err
	}
	other, err := user(ctx, s.ident(), peer, false)
	if err != nil {
		return err
	}
	if other.Status != "active" || !expires.After(time.Now()) {
		return ErrInvalid
	}
	if from == 0 {
		from = c.Last + 1
	} else {
		var found int
		err = s.DB.QueryRowContext(ctx, "SELECT 1 FROM im_messages WHERE conversation_id=? AND seq=? AND seq>=? AND created_at>=UTC_TIMESTAMP(6)-INTERVAL 2 YEAR", cid, from, c.First).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInvalid
		}
		if err != nil {
			return err
		}
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO im_invitations(conversation_id,user_id,history_start_seq,expires_at,invited_by)
 VALUES(?,?,?,?,?) ON DUPLICATE KEY UPDATE history_start_seq=VALUES(history_start_seq),expires_at=VALUES(expires_at),invited_by=VALUES(invited_by)`, cid, peer, from, expires.UTC(), id)
	return err
}

type Invitation struct {
	User    int64     `json:"user_id"`
	Name    string    `json:"name"`
	First   int64     `json:"history_start_seq"`
	Expires time.Time `json:"expires_at"`
}

func (s *Store) Invitations(ctx context.Context, cid, id int64) ([]Invitation, error) {
	c, err := s.open(ctx, cid, id)
	if err != nil {
		return nil, err
	}
	if s.Manages == nil || c.Kind == "direct" || c.Kind == "group" {
		return nil, ErrDenied
	}
	allowed, err := s.Manages(ctx, c.Kind, c.scope, id)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrDenied
	}
	rows, err := s.DB.QueryContext(ctx, "SELECT user_id,history_start_seq,expires_at FROM im_invitations WHERE conversation_id=? AND expires_at>UTC_TIMESTAMP(6) ORDER BY user_id", cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Invitation{}
	for rows.Next() {
		var v Invitation
		if err = rows.Scan(&v.User, &v.First, &v.Expires); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range out {
		u, err := user(ctx, s.ident(), out[i].User, false)
		if err == nil {
			out[i].Name = u.Name
		} else if !errors.Is(err, ErrDenied) {
			return nil, err
		}
	}
	return out, nil
}
