package repository

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"starter/model"
)

func TestLoginCommit(t *testing.T) {
	logErr := errors.New("login log unavailable")
	for _, tc := range []struct {
		name, digest string
		status       int
		want         error
	}{
		{"password replaced", "new", 1, model.ErrDenied},
		{"disabled", "verified", 0, model.ErrDenied},
		{"log failed", "verified", 1, logErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			db, err := gorm.Open(mysql.New(mysql.Config{Conn: conn, SkipInitializeWithVersion: true}), &gorm.Config{Logger: logger.Discard})
			if err != nil {
				t.Fatal(err)
			}
			mock.ExpectBegin()
			mock.ExpectQuery("SELECT .* FROM `sys_user` WHERE id=.*FOR UPDATE").WithArgs(42, 1).WillReturnRows(sqlmock.NewRows([]string{"id", "password", "status"}).AddRow(42, tc.digest, tc.status))
			if tc.want == logErr {
				mock.ExpectExec("INSERT INTO `sys_session`").WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec("INSERT INTO `sys_refresh_token`").WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec("INSERT INTO `sys_login_log`").WillReturnError(logErr)
			}
			mock.ExpectRollback()
			err = (AuthRepository{DB: db}).Create(t.Context(), model.Session{UserID: 42, ID: "sid"}, model.RefreshToken{SessionID: "sid"}, "verified", model.LoginLog{})
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
