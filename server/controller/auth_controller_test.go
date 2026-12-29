package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"starter/middleware"
	"starter/model"
	"starter/service"
)

type memoryRepo struct {
	u       model.Credentials
	s       model.Session
	records map[string]model.RefreshToken
	logs    []model.LoginLog
}

func (r *memoryRepo) FindUser(context.Context, string) (model.Credentials, error) { return r.u, nil }

func (r *memoryRepo) RecordFailure(_ context.Context, entry model.LoginLog) error {
	r.logs = append(r.logs, entry)
	return nil
}

func (r *memoryRepo) Create(_ context.Context, s model.Session, t model.RefreshToken, verifiedHash string, entry model.LoginLog) error {
	if r.u.Password != verifiedHash {
		return model.ErrDenied
	}
	entry.Success = true
	r.logs = append(r.logs, entry)
	r.s = s
	r.records = map[string]model.RefreshToken{t.TokenHash: t}
	return nil
}

func (r *memoryRepo) Active(_ context.Context, sid string, id uint64, now time.Time) error {
	if r.u.Status != 1 || r.s.ID != sid || r.s.UserID != id || !r.s.Active(now) {
		return model.ErrDenied
	}
	return nil
}

func (r *memoryRepo) Revoke(_ context.Context, digest string, now time.Time) error {
	if _, ok := r.records[digest]; ok {
		r.s.RevokedAt = &now
	}
	return nil
}

func (r *memoryRepo) Rotate(_ context.Context, old, next string, now time.Time) (model.Session, error) {
	record, ok := r.records[old]
	if !ok || !r.s.Active(now) {
		return model.Session{}, model.ErrDenied
	}
	if record.RequiresRevocation(r.u) {
		r.s.RevokedAt = &now
		return model.Session{}, model.ErrDenied
	}
	record.UsedAt = &now
	r.records[old] = record
	r.records[next] = model.RefreshToken{TokenHash: next, SessionID: r.s.ID}
	return r.s, nil
}

func TestAuthFlow(t *testing.T) {
	digest, err := bcrypt.GenerateFromPassword([]byte("pass"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo := &memoryRepo{u: model.Credentials{ID: 42, Password: string(digest), Status: 1}}
	now := time.Now().Truncate(time.Second)
	m := NewAuthController(service.NewAuthService(repo, "test-key", func() time.Time { return now }), true)
	engine := gin.New()
	m.Register(engine.Group("/api/v1"))
	engine.GET("/protected", middleware.Require(m.service), func(c *gin.Context) {
		if c.MustGet("userID") != uint64(42) {
			t.Error("wrong user")
		}
		if c.MustGet("sessionID") != repo.s.ID {
			t.Error("wrong session")
		}
		c.Status(204)
	})
	request := func(route, body string, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/v1/auth/"+route, strings.NewReader(body))
		if route == "protected" {
			req = httptest.NewRequest("GET", "/protected", nil)
			req.Header.Set("Authorization", "Bearer "+body)
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s: got %d, want %d", route, w.Code, want)
		}
		return w
	}
	read := func(w *httptest.ResponseRecorder) (string, *http.Cookie) {
		t.Helper()
		var response struct {
			Data struct {
				AccessToken string `json:"accessToken"`
			}
		}
		if json.Unmarshal(w.Body.Bytes(), &response) != nil || response.Data.AccessToken == "" {
			t.Fatal("missing access token")
		}
		cookies := w.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatal("missing cookie")
		}
		c := cookies[0]
		if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/api/v1/auth" || c.Value == "" || strings.Contains(w.Body.String(), c.Value) {
			t.Fatal("invalid refresh cookie")
		}
		return response.Data.AccessToken, c
	}
	const login = `{"username":"alice","password":"pass"}`
	request("login", `{"username":"alice","password":"bad"}`, nil, 401)
	access, first := read(request("login", login, nil, 200))
	if len(repo.logs) != 2 || repo.logs[0].Success || !repo.logs[1].Success || repo.logs[0].Username != "alice" || repo.logs[1].IP != "192.0.2.1" {
		t.Fatalf("login events: %+v", repo.logs)
	}
	request("protected", access, nil, 204)
	request("protected", access+"x", nil, 401)
	now = now.Add(service.AccessTTL)
	request("protected", access, nil, 401)
	fresh, second := read(request("refresh", "", first, 200))
	if first.Value == second.Value {
		t.Fatal("cookie did not rotate")
	}
	request("protected", fresh, nil, 204)
	request("refresh", "", first, 401)
	request("protected", fresh, nil, 401)
	request("refresh", "", second, 401)
	access, first = read(request("login", login, nil, 200))
	repo.u.Status = 0
	request("protected", access, nil, 401)
	request("refresh", "", first, 401)
	request("login", login, nil, 401)
	repo.u.Status = 1
	access, first = read(request("login", login, nil, 200))
	logout := request("logout", "", first, 200)
	if logout.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatal("cookie not cleared")
	}
	request("protected", access, nil, 401)
	request("refresh", "", first, 401)
	request("logout", "", nil, 200)
}

func TestLoginLimit(t *testing.T) {
	var l loginLimiter
	now := time.Now()
	for i := 0; i < 10; i++ {
		if !l.allow("a", now) {
			t.Fatal("early rate limit")
		}
	}
	if l.allow("a", now) || !l.allow("b", now) || !l.allow("a", now.Add(time.Minute)) {
		t.Fatal("incorrect IP or window isolation")
	}
}
