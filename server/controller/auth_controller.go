package controller

import (
	"errors"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"starter/common/result"
	"starter/middleware"
	"starter/model"
	"starter/service"
)

const cookieName = "refreshToken"

type AuthController struct {
	service *service.AuthService
	secure  bool
	limit   loginLimiter
}

func NewAuthController(s *service.AuthService, secure bool) *AuthController {
	return &AuthController{service: s, secure: secure}
}

func (m *AuthController) Register(api *gin.RouterGroup) {
	group := api.Group("/auth")
	group.POST("/login", m.login)
	group.POST("/refresh", m.refresh)
	group.POST("/logout", m.logout)
}

func (m *AuthController) login(c *gin.Context) {
	if !m.limit.allow(c.ClientIP(), time.Now()) {
		result.Fail(c, 429, "RATE_LIMITED", "登录过于频繁，请稍后重试")
		return
	}
	var input struct {
		Username string `json:"username" binding:"required,max=64"`
		Password string `json:"password" binding:"required"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	if err := bindJSON(c, &input); err != nil {
		failure(c, err)
		return
	}
	if strings.TrimSpace(input.Username) == "" {
		failure(c, inputError("用户名不能为空"))
		return
	}
	pair, err := m.service.Login(c.Request.Context(), input.Username, input.Password, c.ClientIP())
	m.respond(c, pair, err)
}

func (m *AuthController) refresh(c *gin.Context) {
	raw, _ := c.Cookie(cookieName)
	pair, err := m.service.Refresh(c.Request.Context(), raw)
	if errors.Is(err, model.ErrDenied) {
		m.cookie(c, service.Tokens{})
	}
	m.respond(c, pair, err)
}

func (m *AuthController) logout(c *gin.Context) {
	if raw, _ := c.Cookie(cookieName); raw != "" {
		if err := m.service.Logout(c.Request.Context(), raw); err != nil {
			middleware.AuthError(c, err)
			return
		}
	}
	m.cookie(c, service.Tokens{})
	result.OK(c, nil)
}

func (m *AuthController) cookie(c *gin.Context, pair service.Tokens) {
	cookie := &http.Cookie{
		Name: cookieName, Value: pair.Refresh, Path: path.Dir(c.FullPath()),
		HttpOnly: true, Secure: m.secure, SameSite: http.SameSiteStrictMode, Expires: pair.Expires,
	}
	if pair.Refresh == "" {
		cookie.MaxAge = -1
	}
	http.SetCookie(c.Writer, cookie)
}

func (m *AuthController) respond(c *gin.Context, pair service.Tokens, err error) {
	if err != nil {
		middleware.AuthError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	m.cookie(c, pair)
	result.OK(c, gin.H{"accessToken": pair.Access})
}

type loginLimiter struct {
	mu       sync.Mutex
	reset    time.Time
	attempts map[string]int
}

func (l *loginLimiter) allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !now.Before(l.reset) {
		l.reset = now.Add(time.Minute)
		l.attempts = make(map[string]int)
	}
	if l.attempts[ip] >= 10 {
		return false
	}
	l.attempts[ip]++
	return true
}
