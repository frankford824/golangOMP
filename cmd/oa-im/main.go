package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-sql-driver/mysql"
	"workflow/internal/im"
	"workflow/internal/oa/office"
	"workflow/internal/oa/orders"
	"workflow/internal/oa/platform"
	"workflow/transport"
)

func connect(ctx context.Context, key, principal string) (*sql.DB, error) {
	cfg, err := mysql.ParseDSN(os.Getenv(key))
	if err != nil || cfg.User != principal || cfg.DBName == "" || cfg.DBName != os.Getenv("OA_FORMAL_DATABASE") || cfg.DBName == "yongbo_oa" {
		return nil, fmt.Errorf("invalid OA IM database configuration (%s)", key)
	}
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 6 * time.Second
	cfg.WriteTimeout = 6 * time.Second
	driver, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, errors.New("invalid OA database connector")
	}
	db := sql.OpenDB(driver)
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(8)
	db.SetConnMaxLifetime(4 * time.Minute)
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("OA database unavailable (%s)", key)
	}
	return db, nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}
func run(ctx context.Context) error {
	g := im.Gateway{URL: "http://127.0.0.1:18196", Key: os.Getenv("YB_IM_API_KEY"), Secret: os.Getenv("YB_IM_JWT"), Client: &http.Client{Timeout: 3 * time.Second}}
	if len(g.Key) < 32 || len(g.Secret) < 32 {
		return errors.New("OA IM gateway credentials are missing")
	}
	db, err := connect(ctx, "OA_EXTENSION_DSN", "oa_formal_extension")
	if err != nil {
		return err
	}
	defer db.Close()
	src, err := connect(ctx, "OA_SOURCE_DSN", "oa_formal_reader")
	if err != nil {
		return err
	}
	defer src.Close()
	for _, table := range []string{"im_conversations", "im_groups", "im_group_members", "im_conversation_state", "im_pinned_messages", "im_message_details", "im_message_changes", "im_chat_files", "im_message_payloads"} {
		var ready int
		if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE conversation_id=0").Scan(&ready); err != nil {
			if table == "im_conversations" {
				if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM im_conversations WHERE id=0").Scan(&ready); err == nil {
					continue
				}
			}
			return fmt.Errorf("IM schema %s unavailable: %w", table, err)
		}
	}
	store := &im.Store{DB: db, Identity: src, Files: newChatStorage()}
	store.Shops = func(ctx context.Context, u im.User) (map[string]string, error) {
		base, _, shops, err := orders.ShopBindingDirectory(ctx, u.Employee)
		if err != nil {
			return nil, err
		}
		scopes, err := office.ShopOverrides(ctx, db, u.ID)
		if err != nil {
			return nil, err
		}
		if base == nil {
			base = map[string]bool{}
		}
		for id, allow := range scopes {
			base[id] = allow
		}
		out := map[string]string{}
		for _, shop := range shops {
			if base[shop.ID] {
				out[shop.ID] = shop.Name
			}
		}
		for id, ok := range base {
			if ok && out[id] == "" {
				out[id] = "店铺 " + id
			}
		}
		return out, nil
	}
	store.Manages = func(ctx context.Context, kind, scope string, id int64) (bool, error) {
		var marker int
		query := `SELECT 1 FROM oa_office_org_managers WHERE org_kind=? AND org_id=? AND manager_id=?`
		args := []any{kind, scope, id}
		if kind == "shop" {
			query = "SELECT 1 FROM im_shop_stewards WHERE shop_id=? AND user_id=?"
			args = []any{scope, id}
		}
		err := db.QueryRowContext(ctx, query, args...).Scan(&marker)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return marker == 1, err
	}
	go runOutbox(ctx, store, g)
	r := http.NewServeMux()
	r.Handle("/v1/im/", transport.NewOAIMRouter(store, g, "http://127.0.0.1:8080"))
	orderMux := http.NewServeMux()
	orders.Mount(orderMux, db, nil)
	r.Handle("GET /oa-api/orders/order-lines", platform.Trace(platform.NewIdentity("http://127.0.0.1:8080").Authenticate(orderMux)))
	r.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	srv := &http.Server{Addr: "127.0.0.1:18195", Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 8 * time.Minute, WriteTimeout: 8 * time.Minute}
	go func() {
		<-ctx.Done()
		end, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(end)
	}()
	err = srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
func runOutbox(ctx context.Context, s *im.Store, g im.Gateway) {
	timer := time.NewTicker(time.Second)
	defer timer.Stop()
	var sweep time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if time.Since(sweep) > time.Hour {
			for _, q := range []string{
				"DELETE FROM im_message_changes WHERE created_at<UTC_TIMESTAMP(6)-INTERVAL 2 YEAR LIMIT 1000",
				"DELETE FROM im_message_details WHERE (conversation_id,message_seq) IN (SELECT conversation_id,seq FROM im_messages WHERE created_at<UTC_TIMESTAMP(6)-INTERVAL 2 YEAR) LIMIT 1000",
				"DELETE FROM im_message_payloads WHERE (conversation_id,message_seq) IN (SELECT conversation_id,seq FROM im_messages WHERE created_at<UTC_TIMESTAMP(6)-INTERVAL 2 YEAR) LIMIT 1000",
				"DELETE FROM im_messages WHERE created_at<UTC_TIMESTAMP(6)-INTERVAL 2 YEAR LIMIT 1000",
				"DELETE FROM im_online WHERE expires_at<UTC_TIMESTAMP(6) LIMIT 1000",
			} {
				if _, err := s.DB.ExecContext(ctx, q); err != nil && !strings.Contains(err.Error(), "context canceled") {
					log.Printf("IM retention: %v", err)
				}
			}
			sweep = time.Now()
		}
		for i := 0; i < 30; i++ {
			sent, err := s.PublishNext(ctx, g)
			if err != nil {
				log.Printf("IM outbox: %v", err)
				break
			}
			if !sent {
				break
			}
		}
	}
}
