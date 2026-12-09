package im

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

// This test shadows every referenced table with a connection-local temporary
// table. It never truncates or writes a row in existing business tables.
func TestMySQLChatRecovery(t *testing.T) {
	dsn := os.Getenv("YB_IM_TEST_DSN")
	if dsn == "" {
		t.Skip("YB_IM_TEST_DSN must identify an authorized MySQL test connection")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	run := func(stmt string) {
		t.Helper()
		if _, e := db.ExecContext(ctx, stmt); e != nil {
			t.Fatal(e)
		}
	}
	for _, q := range []string{
		"CREATE TEMPORARY TABLE users (id BIGINT PRIMARY KEY,display_name VARCHAR(100),status VARCHAR(20),department_id BIGINT,team_id BIGINT,employee_no INT)",
		"CREATE TEMPORARY TABLE org_departments (id BIGINT PRIMARY KEY,name VARCHAR(100),enabled INT)",
		"CREATE TEMPORARY TABLE org_teams (id BIGINT PRIMARY KEY,name VARCHAR(100),enabled INT)",
		"INSERT INTO users VALUES(1,'运营甲','active',11,21,101),(2,'设计乙','active',11,21,102),(3,'同事丙','active',12,22,103)",
		"INSERT INTO org_departments VALUES(11,'设计',1),(12,'运营',1)",
		"INSERT INTO org_teams VALUES(21,'设计一组',1),(22,'运营一组',1)",
	} {
		run(q)
	}
	root := os.Getenv("YB_IM_TEST_MIGRATIONS_DIR")
	if root == "" {
		root = "../../db/migrations"
	}
	for _, migration := range []string{"160_im_conversations.sql", "161_im_groups_chat_features.sql", "162_im_files_business_cards.sql"} {
		b, err := os.ReadFile(root + "/" + migration)
		if err != nil {
			t.Fatal(err)
		}
		for _, stmt := range strings.Split(string(b), ";") {
			sql := strings.TrimSpace(stmt)
			if sql == "" {
				continue
			}
			const prefix = "CREATE TABLE IF NOT EXISTS im_"
			if !strings.HasPrefix(sql, prefix) {
				t.Fatal("invalid IM temporary fixture statements")
			}
			run("CREATE TEMPORARY TABLE im_" + strings.TrimPrefix(sql, prefix))
		}
	}
	service := &Store{DB: db, Manages: func(context.Context, string, string, int64) (bool, error) { return true, nil }}
	channels, err := service.List(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	var cid int64
	for _, c := range channels {
		if c.Kind == "team" {
			cid = c.ID
		}
	}
	if cid == 0 {
		t.Fatal("organization team channel was not found")
	}
	t.Run("Lost acknowledgement retries one message", func(t *testing.T) {
		key := uuid.NewString()
		one, err := service.Send(ctx, cid, 1, key, "断网恢复")
		if err != nil {
			t.Fatal(err)
		}
		retry, err := service.Send(ctx, cid, 1, key, "断网恢复")
		if err != nil || retry.Seq != one.Seq {
			t.Fatalf("%+v %v", retry, err)
		}
		if _, err = service.Send(ctx, cid, 1, key, "重复键冲突"); !errors.Is(err, ErrConflict) {
			t.Fatal(err)
		}
	})
	t.Run("Second device uses its own cursor", func(t *testing.T) {
		second, err := service.Send(ctx, cid, 2, uuid.NewString(), "同事回复")
		if err != nil {
			t.Fatal(err)
		}
		fresh, err := service.Messages(ctx, cid, 1, 0, "")
		if err != nil || len(fresh.Messages) != 2 || fresh.Next != second.Seq {
			t.Fatalf("%+v %v", fresh, err)
		}
		incremental, err := service.Messages(ctx, cid, 1, 1, "")
		if err != nil || len(incremental.Messages) != 1 || incremental.Messages[0].Seq != second.Seq {
			t.Fatalf("%+v %v", incremental, err)
		}
	})
	t.Run("Transfer revokes old channel and an invitation has an explicit history floor", func(t *testing.T) {
		run("UPDATE users SET department_id=12,team_id=22 WHERE id=2")
		if _, err := service.Messages(ctx, cid, 2, 0, ""); !errors.Is(err, ErrDenied) {
			t.Fatal(err)
		}
		if _, err := service.Send(ctx, cid, 2, uuid.NewString(), "已移除"); !errors.Is(err, ErrDenied) {
			t.Fatal(err)
		}
		found, err := service.List(ctx, 2)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range found {
			if c.ID == cid {
				t.Fatal("revoked channel remains visible")
			}
		}
		if err = service.Invite(ctx, cid, 1, 2, 2, time.Now().Add(time.Hour), false); err != nil {
			t.Fatal(err)
		}
		page, err := service.Messages(ctx, cid, 2, 0, "")
		if err != nil || len(page.Messages) != 1 || page.Messages[0].Seq != 2 {
			t.Fatalf("%+v %v", page, err)
		}
		if err = service.Invite(ctx, cid, 1, 2, 0, time.Time{}, true); err != nil {
			t.Fatal(err)
		}
		if _, err = service.Messages(ctx, cid, 2, 0, ""); !errors.Is(err, ErrDenied) {
			t.Fatal(err)
		}
	})
	t.Run("Ordinary employee creates a group and later membership is independent of their organization", func(t *testing.T) {
		key := uuid.NewString()
		group, err := service.CreateGroup(ctx, 2, key, "联调自建群", []int64{1})
		if err != nil || group.Kind != "group" || group.Role != "owner" || !group.CanInvite {
			t.Fatalf("%+v %v", group, err)
		}
		replay, err := service.CreateGroup(ctx, 2, key, "联调自建群", []int64{1})
		if err != nil || replay.ID != group.ID {
			t.Fatal("duplicate group", err)
		}
		if _, err = service.Messages(ctx, group.ID, 3, 0, ""); !errors.Is(err, ErrDenied) {
			t.Fatal("uninvited account has history", err)
		}
		posted, err := service.Send(ctx, group.ID, 1, uuid.NewString(), "一次发群消息")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = service.Send(ctx, group.ID, 2, uuid.NewString(), "成员回复"); err != nil {
			t.Fatal(err)
		}
		if err = service.UpdateGroup(ctx, group.ID, 1, GroupUpdate{Action: "add", Peer: 3}); !errors.Is(err, ErrDenied) {
			t.Fatal("ordinary group member should not manage membership", err)
		}
		if err = service.UpdateGroup(ctx, group.ID, 2, GroupUpdate{Action: "add", Peer: 3}); err != nil {
			t.Fatal(err)
		}
		page, err := service.Messages(ctx, group.ID, 3, 0, "")
		if err != nil || len(page.Messages) != 0 {
			t.Fatalf("join exposed earlier history: %+v %v", page, err)
		}
		if err = service.UpdateGroup(ctx, group.ID, 2, GroupUpdate{Action: "remove", Peer: 1}); err != nil {
			t.Fatal(err)
		}
		if _, err = service.OneMessage(ctx, group.ID, 1, posted.Seq); !errors.Is(err, ErrDenied) {
			t.Fatal("removed group member retained history", err)
		}
	})
	t.Run("Message changes, replies, forwards, pins and read receipts", func(t *testing.T) {
		dm, err := service.Direct(ctx, 1, 2)
		if err != nil {
			t.Fatal(err)
		}
		first, err := service.Send(ctx, dm.ID, 1, uuid.NewString(), "原文")
		if err != nil {
			t.Fatal(err)
		}
		reply, err := service.SendContent(ctx, dm.ID, 2, MessageInput{Key: uuid.NewString(), Body: "回复", ReplyTo: first.Seq})
		if err != nil || reply.ReplyTo != first.Seq {
			t.Fatalf("%+v %v", reply, err)
		}
		edited := "修改后的内容"
		if err = service.ChangeMessage(ctx, dm.ID, 2, first.Seq, &edited); !errors.Is(err, ErrDenied) {
			t.Fatal("peer edited another person's message", err)
		}
		if err = service.ChangeMessage(ctx, dm.ID, 1, first.Seq, &edited); err != nil {
			t.Fatal(err)
		}
		page, err := service.Messages(ctx, dm.ID, 2, reply.Seq, "")
		if err != nil || len(page.Messages) != 1 || page.Messages[0].Seq != first.Seq || page.Messages[0].Body != edited || page.Next != reply.Seq+1 {
			t.Fatalf("edit did not advance device cursor: %+v %v", page, err)
		}
		replay, err := service.Send(ctx, dm.ID, 1, first.Key, "原文")
		if err != nil || replay.Seq != first.Seq || replay.Body != edited {
			t.Fatalf("edited original send lost idempotency: %+v %v", replay, err)
		}
		forward, err := service.SendContent(ctx, dm.ID, 2, MessageInput{Key: uuid.NewString(), ForwardID: dm.ID, ForwardAt: first.Seq})
		if err != nil || forward.Forwarded != first.Name || forward.Body != edited {
			t.Fatalf("%+v %v", forward, err)
		}
		if err = service.PinMessage(ctx, dm.ID, 1, first.Seq); err != nil {
			t.Fatal(err)
		}
		on := true
		if err = service.SetState(ctx, dm.ID, 2, ConversationState{Read: forward.Seq, Pinned: &on, Muted: &on}); err != nil {
			t.Fatal(err)
		}
		refresh, err := service.List(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		for _, conv := range refresh {
			if conv.ID == dm.ID && (conv.PeerRead != forward.Seq || conv.PinSeq != first.Seq || conv.Pinned || conv.Muted) {
				t.Fatalf("read receipt or personal settings incorrect: %+v", conv)
			}
		}
		if err = service.ChangeMessage(ctx, dm.ID, 1, first.Seq, nil); err != nil {
			t.Fatal(err)
		}
		removed, err := service.Messages(ctx, dm.ID, 2, forward.Seq, "")
		if err != nil || len(removed.Messages) != 1 || !removed.Messages[0].Revoked || removed.Messages[0].Body != "" {
			t.Fatalf("retraction did not scrub cached content: %+v %v", removed, err)
		}
	})
	t.Run("Direct history remains read only after peer deactivation", func(t *testing.T) {
		one, err := service.Direct(ctx, 1, 2)
		if err != nil {
			t.Fatal(err)
		}
		two, err := service.Direct(ctx, 2, 1)
		if err != nil || one.ID != two.ID {
			t.Fatal("DM pair duplicated", err)
		}
		if _, err = service.Send(ctx, one.ID, 2, uuid.NewString(), "留存"); err != nil {
			t.Fatal(err)
		}
		run("UPDATE users SET status='disabled' WHERE id=2")
		if _, err = service.Send(ctx, one.ID, 1, uuid.NewString(), "不应投递"); !errors.Is(err, ErrDenied) {
			t.Fatal(err)
		}
		p, err := service.Messages(ctx, one.ID, 1, 0, "")
		if err != nil || len(p.Messages) == 0 {
			t.Fatalf("%+v %v", p, err)
		}
		if _, err = service.Messages(ctx, one.ID, 2, 0, ""); !errors.Is(err, ErrDenied) {
			t.Fatal(err)
		}
	})
	t.Run("Shared assets follow message visibility and disappear after retraction", func(t *testing.T) {
		run("UPDATE users SET status='active' WHERE id=2")
		group, err := service.CreateGroup(ctx, 1, uuid.NewString(), "共享文件验收", []int64{3})
		if err != nil {
			t.Fatal(err)
		}
		first, err := service.SendContent(ctx, group.ID, 1, MessageInput{Key: uuid.NewString(), Asset: 42, AssetName: "验收附件.png"})
		if err != nil {
			t.Fatal(err)
		}
		files, err := service.SharedAssets(ctx, group.ID, 3, 0)
		if err != nil || len(files) != 1 || files[0].Asset != 42 || files[0].Seq != first.Seq {
			t.Fatalf("shared file missing: %+v %v", files, err)
		}
		if _, err := service.SharedAssets(ctx, group.ID, 2, 0); !errors.Is(err, ErrDenied) {
			t.Fatal("non-member could read the file list", err)
		}
		if err := service.ChangeMessage(ctx, group.ID, 1, first.Seq, nil); err != nil {
			t.Fatal(err)
		}
		files, err = service.SharedAssets(ctx, group.ID, 3, 0)
		if err != nil || len(files) != 0 {
			t.Fatalf("retracted reference remained in the file list: %+v %v", files, err)
		}
		page, err := service.Messages(ctx, group.ID, 3, first.Seq, "")
		if err != nil || len(page.Messages) != 1 || !page.Messages[0].Revoked || page.Messages[0].Asset != 0 || page.Messages[0].AssetName != "" {
			t.Fatalf("retraction did not clear attachment metadata on a second device: %+v %v", page, err)
		}
	})
}
