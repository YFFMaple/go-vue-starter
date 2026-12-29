package bootstrap

import (
	"database/sql"
	"errors"

	"github.com/golang-migrate/migrate/v4"
	driver "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"starter/config"
)

func Open(cfg config.Config) (*gorm.DB, error) {
	return gorm.Open(mysql.Open(cfg.Database.DSN), &gorm.Config{TranslateError: true, Logger: logger.Discard})
}

func Migrate(pool *sql.DB, source string) error {
	d, err := driver.WithInstance(pool, &driver.Config{})
	if err != nil {
		return err
	}
	m, err := migrate.NewWithDatabaseInstance(source, "mysql", d)
	if err != nil {
		return err
	}
	defer m.Close()
	if err = m.Up(); errors.Is(err, migrate.ErrNoChange) {
		return nil
	}
	return err
}

func Seed(db *gorm.DB, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var role struct{ ID uint64 }
		if err := tx.Table("sys_role").Where("code='admin'").Take(&role).Error; err != nil {
			return err
		}
		var count int64
		if err := tx.Table("sys_user_role").Where("role_id=?", role.ID).Count(&count).Error; err != nil || count > 0 {
			return err
		}
		if err := tx.Exec("INSERT INTO sys_user(username,nickname,password) VALUES ('admin','系统管理员',?)", string(hash)).Error; err != nil {
			return err
		}
		return tx.Exec("INSERT INTO sys_user_role(user_id,role_id) VALUES (LAST_INSERT_ID(),?)", role.ID).Error
	})
}
