package integration

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	driver "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/google/uuid"

	"starter/bootstrap"
	"starter/config"
	"starter/model"
	"starter/repository"
	"starter/router"
	"starter/service"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestMySQL(t *testing.T) {
	dsn := os.Getenv("STARTER_TEST_MYSQL")
	if dsn == "" {
		t.Skip("set STARTER_TEST_MYSQL to run against a disposable MySQL instance")
	}
	cfg, err := mysql.ParseDSN(dsn)
	check(t, err)
	if cfg.DBName != "" {
		t.Fatal("omit the database name, this test creates its own database")
	}
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	check(t, err)
	defer admin.Close()
	name := "starter_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	_, err = admin.Exec("CREATE DATABASE " + name + " CHARACTER SET utf8mb4")
	check(t, err)
	defer func() {
		if _, err := admin.Exec("DROP DATABASE " + name); err != nil {
			t.Error(err)
		}
	}()
	cfg.DBName, cfg.ParseTime, cfg.MultiStatements = name, true, true
	pool, err := sql.Open("mysql", cfg.FormatDSN())
	check(t, err)
	defer pool.Close()
	d, err := driver.WithInstance(pool, &driver.Config{})
	check(t, err)
	m, err := migrate.NewWithDatabaseInstance("file://../../doc/sql/mysql/migration", "mysql", d)
	check(t, err)
	defer m.Close()
	check(t, m.Migrate(6))
	cfg.MultiStatements = false
	var app config.Config
	app.Database.DSN = cfg.FormatDSN()
	db, err := bootstrap.Open(app)
	check(t, err)
	conn, err := db.DB()
	check(t, err)
	defer conn.Close()
	password := uuid.NewString()
	check(t, bootstrap.Seed(db, password))
	check(t, m.Up())
	t.Run("scope on joined business rows", func(t *testing.T) {
		// 模拟业务表及其归属列，校验范围并集不会越过已有筛选条件。
		const orders = `(SELECT 1 id, 42 owner_id, 3 org_id, 1 visible
			UNION ALL SELECT 2, 77, 5, 1
			UNION ALL SELECT 3, 42, 5, 0
			UNION ALL SELECT 4, 77, 3, 1) AS o`
		department := uint64(5)
		actor := model.Profile{User: model.User{ID: 42, DepartmentID: &department}}
		columns := repository.ScopeColumns{Table: "o", Owner: "owner_id", Department: "org_id"}
		for _, tc := range []struct {
			scopes []string
			want   string
		}{
			{nil, ""}, {[]string{"SELF"}, "1"}, {[]string{"DEPT"}, "2"},
			{[]string{"SELF", "DEPT"}, "1,2"}, {[]string{"ALL"}, "1,2,4"},
		} {
			actor.Scopes = map[string][]string{"order:list": tc.scopes, "order:edit": {"ALL"}}
			q := db.Table(orders).Joins("JOIN (SELECT 1 visible) f ON f.visible=o.visible").Where("o.visible=?", 1)
			var got []string
			check(t, repository.WithDataScope(q, actor, "order:list", columns).Order("o.id").Pluck("o.id", &got).Error)
			if strings.Join(got, ",") != tc.want {
				t.Fatalf("scopes %v returned %v, want %s", tc.scopes, got, tc.want)
			}
		}
	})
	t.Run("dictionary cache across instances", func(t *testing.T) {
		ctx := t.Context()
		var id uint64
		check(t, conn.QueryRow("SELECT id FROM sys_user WHERE username='admin'").Scan(&id))
		repo := repository.SystemRepository{DB: db}
		reader, err := service.NewAccessService(repo)
		check(t, err)
		writer, err := service.NewAccessService(repo)
		check(t, err)
		const code = "cache.check"
		data, err := writer.Run(ctx, id, model.DictionaryManage, true, func(s service.SystemService) (any, error) {
			return s.SaveDictionary(ctx, model.Dictionary{Code: code, Name: "验证缓存", Enabled: true})
		})
		check(t, err)
		parent := data.(model.Dictionary).ID
		read := func(want string) {
			t.Helper()
			data, err := reader.Run(ctx, id, "", false, func(s service.SystemService) (any, error) {
				return s.DictionaryOptions(ctx, code)
			})
			check(t, err)
			rows := data.([]model.DictionaryOption)
			if want == "" && len(rows) == 0 {
				return
			}
			if len(rows) != 1 || rows[0].Label != want {
				t.Fatalf("got %v, want %q", rows, want)
			}
			rows[0].Label = "caller mutation"
		}
		read("")
		item := model.DictionaryItem{DictionaryID: parent, Enabled: true, DictionaryOption: model.DictionaryOption{Value: "k"}}
		for _, label := range []string{"初始", "修改"} {
			item.Label = label
			data, err = writer.Run(ctx, id, model.DictionaryManage, true, func(s service.SystemService) (any, error) { return s.SaveDictionaryItem(ctx, item) })
			check(t, err)
			item = data.(model.DictionaryItem)
			read(label)
			read(label)
		}
		_, err = writer.Run(ctx, id, model.DictionaryManage, true, func(s service.SystemService) (any, error) {
			return nil, s.DeleteDictionaryItem(ctx, parent, item.ID, item.Version)
		})
		check(t, err)
		read("")
	})
	gin.SetMode(gin.ReleaseMode)
	for _, suite := range []string{"rbac", "scopes", "positions", "settings", "files", "account", "tasks", "notices", "excel"} {
		t.Run(suite, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			h, err := router.New(ctx, db, uuid.NewString(), false, config.Files{Directory: t.TempDir(), MaxBytes: 10 << 20})
			check(t, err)
			srv := httptest.NewServer(h)
			defer srv.Close()
			cmd := exec.CommandContext(ctx, "node", filepath.Join("..", "..", "scripts", suite+".test.mjs"))
			cmd.Env = append(os.Environ(), "STARTER_TEST_MYSQL=", "STARTER_TEST_DB=disposable", "STARTER_API="+srv.URL+"/api/v1", "ADMIN_PASSWORD="+password)
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, output)
			}
		})
	}
	t.Run("audit rollback", func(t *testing.T) {
		var id uint64
		check(t, conn.QueryRow("SELECT id FROM sys_user WHERE username='admin'").Scan(&id))
		access, err := service.NewAccessService(repository.SystemRepository{DB: db})
		check(t, err)
		_, err = conn.Exec("CREATE TRIGGER fail_audit BEFORE INSERT ON sys_audit_log FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='audit unavailable'")
		check(t, err)
		_, err = access.Run(t.Context(), id, model.DepartmentManage, true, func(s service.SystemService) (any, error) {
			return s.SaveDepartment(t.Context(), model.Department{Name: "rollback_test"})
		})
		if err == nil || !strings.Contains(err.Error(), "audit unavailable") {
			t.Fatalf("expected audit failure, got %v", err)
		}
		var n int
		check(t, conn.QueryRow("SELECT COUNT(*) FROM sys_department WHERE name='rollback_test'").Scan(&n))
		if n != 0 {
			t.Fatal("failed operation persisted")
		}
		var before, after string
		check(t, conn.QueryRow("SELECT nickname FROM sys_user WHERE id=?", id).Scan(&before))
		_, err = access.Run(t.Context(), id, "", true, func(s service.SystemService) (any, error) {
			return nil, s.UpdateNickname(t.Context(), uuid.NewString())
		})
		if err == nil || !strings.Contains(err.Error(), "audit unavailable") {
			t.Fatalf("expected nickname audit failure, got %v", err)
		}
		check(t, conn.QueryRow("SELECT nickname FROM sys_user WHERE id=?", id).Scan(&after))
		if before != after {
			t.Fatal("nickname persisted despite failed audit")
		}
		accountState := func() (string, int) {
			var digest string
			var sessions int
			check(t, conn.QueryRow(`SELECT password, (SELECT COUNT(*) FROM sys_session WHERE user_id=? AND revoked_at IS NULL) FROM sys_user WHERE id=?`, id, id).Scan(&digest, &sessions))
			return digest, sessions
		}
		digest, sessions := accountState()
		_, err = access.Run(t.Context(), id, "", true, func(s service.SystemService) (any, error) {
			return nil, s.ChangePassword(t.Context(), password, uuid.NewString())
		})
		if err == nil || !strings.Contains(err.Error(), "audit unavailable") {
			t.Fatalf("expected password audit failure, got %v", err)
		}
		if current, active := accountState(); current != digest || active != sessions || sessions == 0 {
			t.Fatal("password or session rollback failed")
		}
		_, err = conn.Exec("DROP TRIGGER fail_audit")
		check(t, err)
	})
	if t.Failed() {
		return
	}
	legacyGrants := func() string {
		rows, err := conn.Query(`SELECT CONCAT(rp.role_id, ':', rp.permission, ':', rp.scope)
			FROM sys_role_permission rp JOIN sys_role r ON r.id=rp.role_id
			WHERE r.code <> 'admin' AND rp.scope IN ('SELF','ALL') AND rp.permission <> 'system:notice:list'
			ORDER BY rp.role_id, rp.permission`)
		check(t, err)
		defer rows.Close()
		var grants []string
		for rows.Next() {
			var grant string
			check(t, rows.Scan(&grant))
			grants = append(grants, grant)
		}
		check(t, rows.Err())
		return strings.Join(grants, "\n")
	}
	before := legacyGrants()
	check(t, m.Migrate(6))
	var removed int
	check(t, conn.QueryRow(`SELECT COUNT(*) FROM sys_role_permission WHERE permission IN ('system:notice:list','system:notice:publish','system:task:list','system:task:manage')`).Scan(&removed))
	if removed != 0 {
		t.Fatal("task or notice grants left after downgrade")
	}
	if legacyGrants() != before {
		t.Fatal("downgrade changed existing grants or converted department scopes to SELF or ALL")
	}
	check(t, m.Up())
	if legacyGrants() != before {
		t.Fatal("upgrade changed existing custom role grants")
	}
	var count int
	check(t, conn.QueryRow(`SELECT COUNT(*) FROM sys_role_permission rp JOIN sys_role r ON r.id=rp.role_id WHERE r.code='member' AND rp.permission='system:notice:list' AND rp.scope='ALL'`).Scan(&count))
	if count != 1 {
		t.Fatal("member notice permission missing after re-upgrade")
	}
	check(t, conn.QueryRow(`SELECT COUNT(*) FROM sys_user_role ur JOIN sys_user u ON u.id=ur.user_id JOIN sys_role r ON r.id=ur.role_id WHERE u.username='admin' AND r.code='admin'`).Scan(&count))
	if count != 1 {
		t.Fatal("admin binding lost after downgrade and upgrade")
	}
	check(t, conn.QueryRow(`SELECT COUNT(*) FROM sys_role_permission WHERE scope NOT IN ('ALL','SELF')`).Scan(&count))
	if count != 0 {
		t.Fatal("unexpected permissions after downgrade")
	}
}
