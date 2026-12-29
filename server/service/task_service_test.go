package service

import (
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"starter/model"
	"starter/repository"
)

func taskTestRepo(t *testing.T) (repository.SystemRepository, sqlmock.Sqlmock) {
	t.Helper()
	pool, m, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := m.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		pool.Close()
	})
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: pool, SkipInitializeWithVersion: true}), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	return repository.SystemRepository{DB: db}, m
}

func TestTaskScheduler(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		empty, queryError, auditError bool
	}{
		{name: "no due or unlocked task", empty: true},
		{name: "count accounts"},
		{name: "save failed inspection without database error", queryError: true},
		{name: "audit failure rolls back execution", auditError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, m := taskTestRepo(t)
			rows := sqlmock.NewRows([]string{"id", "code", "name"})
			if !tc.empty {
				rows.AddRow(7, "user_counts", "账号统计")
			}
			m.ExpectBegin()
			m.ExpectQuery(`SELECT .* FROM sys_task WHERE enabled=1 AND next_run_at<=UTC_TIMESTAMP.*FOR UPDATE SKIP LOCKED`).WillReturnRows(rows)
			failure := errors.New("write audit failed")
			if !tc.empty {
				count := m.ExpectQuery(`SELECT COUNT.*FROM sys_user`)
				result := "账号总数 5，已启用 3"
				if tc.queryError {
					count.WillReturnError(errors.New("internal SQL details"))
					result = "账号统计查询失败"
				} else {
					count.WillReturnRows(sqlmock.NewRows([]string{"total", "enabled"}).AddRow(5, 3))
				}
				now := time.Now().UTC().Truncate(time.Millisecond)
				m.ExpectQuery("SELECT UTC_TIMESTAMP").WillReturnRows(sqlmock.NewRows([]string{"now"}).AddRow(now))
				m.ExpectExec("INSERT INTO `sys_task_run`").WithArgs(7, "scheduled", "scheduler", now, !tc.queryError, result).WillReturnResult(sqlmock.NewResult(8, 1))
				m.ExpectExec("UPDATE sys_task SET .*next_run_at=.*TIMESTAMPADD").WithArgs(now, !tc.queryError, result, now, 7).WillReturnResult(sqlmock.NewResult(0, 1))
				audit := m.ExpectExec("INSERT INTO `sys_audit_log`").WithArgs(0, "scheduler", model.TaskManage, 7, sqlmock.AnyArg(), sqlmock.AnyArg())
				if tc.auditError {
					audit.WillReturnError(failure)
				} else {
					audit.WillReturnResult(sqlmock.NewResult(9, 1))
				}
			}
			if tc.auditError {
				m.ExpectRollback()
			} else {
				m.ExpectCommit()
			}
			err := runDueTask(t.Context(), repo)
			if tc.auditError && !errors.Is(err, failure) || !tc.auditError && err != nil {
				t.Fatalf("unexpected scheduler error: %v", err)
			}
		})
	}
}

func TestTaskManualStaleVersion(t *testing.T) {
	repo, m := taskTestRepo(t)
	m.ExpectBegin()
	m.ExpectQuery(`SELECT .* FROM sys_task WHERE id=\? FOR UPDATE`).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"id", "version"}).AddRow(7, 2))
	m.ExpectRollback()
	err := repo.Transaction(t.Context(), false, func(tx repository.SystemRepository) error {
		_, err := (SystemService{repo: tx}).RunTask(t.Context(), 7, 1)
		return err
	})
	if !errors.Is(err, model.Conflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
}
