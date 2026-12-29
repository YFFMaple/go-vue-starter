package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"starter/model"
	"starter/repository"
)

type positionPool struct {
	gorm.ConnPool
	tx *positionTx
}

func (p positionPool) BeginTx(context.Context, *sql.TxOptions) (gorm.ConnPool, error) {
	return p.tx, nil
}

type positionTx struct {
	gorm.ConnPool
	events   []string
	auditErr error
}

func (t *positionTx) Commit() error   { t.events = append(t.events, "commit"); return nil }
func (t *positionTx) Rollback() error { t.events = append(t.events, "rollback"); return nil }
func (t *positionTx) ExecContext(_ context.Context, query string, _ ...any) (sql.Result, error) {
	switch {
	case strings.HasPrefix(query, "INSERT INTO `sys_position`"):
		t.events = append(t.events, "position")
	case strings.HasPrefix(query, "INSERT INTO `sys_audit_log`"):
		t.events = append(t.events, "audit")
		if t.auditErr != nil {
			return nil, t.auditErr
		}
	default:
		return nil, errors.New("unexpected SQL: " + query)
	}
	return positionResult{}, nil
}

type positionResult struct{}

func (positionResult) LastInsertId() (int64, error) { return 42, nil }
func (positionResult) RowsAffected() (int64, error) { return 1, nil }

func TestPositionAuditTransaction(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{{nil, "position,audit,commit"}, {errors.New("audit unavailable"), "position,audit,rollback"}} {
		tx := &positionTx{auditErr: tc.err}
		db, err := gorm.Open(mysql.New(mysql.Config{Conn: positionPool{tx: tx}, SkipInitializeWithVersion: true}), &gorm.Config{DisableAutomaticPing: true, Logger: logger.Discard})
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		repo := repository.SystemRepository{DB: db}
		err = repo.Transaction(ctx, false, func(r repository.SystemRepository) error {
			s := SystemService{repo: r, actor: model.Profile{User: model.User{ID: 7, Username: "admin"}}}
			p, err := s.SavePosition(ctx, model.Position{Code: "qa", Name: "测试"})
			if err == nil && (p.ID != 42 || p.Version != 1) {
				t.Errorf("created %+v", p)
			}
			return err
		})
		if err != tc.err || strings.Join(tx.events, ",") != tc.want {
			t.Errorf("got %v, %v; want %v, %s", err, tx.events, tc.err, tc.want)
		}
	}
}
