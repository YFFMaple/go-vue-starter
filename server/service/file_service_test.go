package service

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"starter/model"
	"starter/repository"
)

type fileSpy struct{ key, deleted string }

func (s *fileSpy) Put(_ context.Context, key string, _ []byte) error   { s.key = key; return nil }
func (s *fileSpy) Open(context.Context, string) (io.ReadCloser, error) { panic("unexpected download") }
func (s *fileSpy) Delete(_ context.Context, key string) error          { s.deleted = key; return nil }

func fileTestService(t *testing.T) (FileService, sqlmock.Sqlmock, *fileSpy) {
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
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: pool, SkipInitializeWithVersion: true}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	access, err := NewAccessService(repository.SystemRepository{DB: db})
	if err != nil {
		t.Fatal(err)
	}
	spy := &fileSpy{}
	return FileService{Access: access, Storage: spy, MaxBytes: 16}, m, spy
}
func expectFileAccess(m sqlmock.Sqlmock, permission string) {
	m.ExpectBegin()
	m.ExpectQuery("SELECT .*sys_user.*").WillReturnRows(sqlmock.NewRows([]string{"id", "username"}).AddRow(1, "admin"))
	m.ExpectQuery("SELECT .*sys_user_role.*").WillReturnRows(sqlmock.NewRows([]string{"permission", "scope"}).AddRow(permission, "ALL"))
}
func TestUploadDeniedBeforeBody(t *testing.T) {
	s, m, _ := fileTestService(t)
	expectFileAccess(m, model.FileList)
	m.ExpectRollback()
	_, err := s.Upload(t.Context(), 1, func() (string, []byte, error) { t.Fatal("read denied upload"); return "", nil, nil })
	if err != Forbidden {
		t.Fatal(err)
	}
}
func TestFileAuditRollback(t *testing.T) {
	failure := errors.New("audit unavailable")
	for _, permission := range []string{model.FileDelete, model.FileUpload} {
		t.Run(permission, func(t *testing.T) {
			s, m, spy := fileTestService(t)
			if permission == model.FileUpload {
				expectFileAccess(m, permission)
				m.ExpectCommit()
				m.ExpectBegin()
				m.ExpectExec("INSERT INTO `sys_file`").WillReturnResult(sqlmock.NewResult(7, 1))
				m.ExpectCommit()
			}
			expectFileAccess(m, permission)
			if permission == model.FileDelete {
				m.ExpectQuery("SELECT .*sys_file.*FOR UPDATE").WillReturnRows(sqlmock.NewRows([]string{"id", "object_key"}).AddRow(7, "keep"))
			}
			m.ExpectExec("UPDATE `sys_file`").WillReturnResult(sqlmock.NewResult(0, 1))
			m.ExpectExec("INSERT INTO `sys_audit_log`").WillReturnError(failure)
			m.ExpectRollback()
			if permission == model.FileDelete {
				if err := s.Delete(t.Context(), 1, 7); !errors.Is(err, failure) || spy.deleted != "" {
					t.Fatalf("%v deleted %q", err, spy.deleted)
				}
				return
			}
			m.ExpectBegin()
			m.ExpectExec("UPDATE `sys_file`").WithArgs("removed", 7, "pending").WillReturnResult(sqlmock.NewResult(0, 1))
			m.ExpectCommit()
			m.ExpectBegin()
			m.ExpectExec("DELETE FROM `sys_file`").WillReturnResult(sqlmock.NewResult(0, 1))
			m.ExpectCommit()
			_, err := s.Upload(t.Context(), 1, func() (string, []byte, error) { return "a.txt", []byte("ok"), nil })
			if !errors.Is(err, failure) || spy.key == "" || spy.deleted != spy.key {
				t.Fatalf("%v %+v", err, spy)
			}
		})
	}
}
