package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"starter/model"
)

const (
	AccessTTL  = 10 * time.Minute
	sessionTTL = 7 * 24 * time.Hour
)

type AuthRepository interface {
	FindUser(context.Context, string) (model.Credentials, error)
	Create(context.Context, model.Session, model.RefreshToken, string, model.LoginLog) error
	RecordFailure(context.Context, model.LoginLog) error
	Rotate(context.Context, string, string, time.Time) (model.Session, error)
	Revoke(context.Context, string, time.Time) error
	Active(context.Context, string, uint64, time.Time) error
}

type AuthService struct {
	repo AuthRepository
	key  []byte
	now  func() time.Time
}

func NewAuthService(repo AuthRepository, secret string, now func() time.Time) *AuthService {
	return &AuthService{repo: repo, key: []byte(secret), now: now}
}

func (s AuthService) Logout(ctx context.Context, raw string) error {
	return s.repo.Revoke(ctx, hash(raw), s.now())
}

type Tokens struct {
	Access, Refresh string
	Expires         time.Time
}

func hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (s AuthService) Login(ctx context.Context, name, password, ip string) (Tokens, error) {
	entry := model.LoginLog{Username: name, IP: ip, CreatedAt: s.now().UTC()}
	denied := func() (Tokens, error) {
		if err := s.repo.RecordFailure(ctx, entry); err != nil {
			return Tokens{}, err
		}
		return Tokens{}, model.ErrDenied
	}
	u, err := s.repo.FindUser(ctx, name)
	if errors.Is(err, model.ErrDenied) {
		return denied()
	}
	if err != nil {
		return Tokens{}, err
	}
	if len(password) > 72 || bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) != nil || u.Status != 1 {
		return denied()
	}
	now := s.now()
	sess := model.Session{ID: uuid.NewString(), UserID: u.ID, ExpiresAt: now.Add(sessionTTL)}
	raw := rand.Text()
	if err := s.repo.Create(ctx, sess, model.RefreshToken{TokenHash: hash(raw), SessionID: sess.ID}, u.Password, entry); errors.Is(err, model.ErrDenied) {
		return denied()
	} else if err != nil {
		return Tokens{}, err
	}
	return s.issue(sess, raw, now)
}

func (s AuthService) Refresh(ctx context.Context, raw string) (Tokens, error) {
	if raw == "" {
		return Tokens{}, model.ErrDenied
	}
	next, now := rand.Text(), s.now()
	sess, err := s.repo.Rotate(ctx, hash(raw), hash(next), now)
	if err != nil {
		return Tokens{}, err
	}
	return s.issue(sess, next, now)
}

func (s AuthService) issue(sess model.Session, raw string, now time.Time) (Tokens, error) {
	exp := now.Add(AccessTTL)
	if sess.ExpiresAt.Before(exp) {
		exp = sess.ExpiresAt
	}
	claims := jwt.RegisteredClaims{Subject: strconv.FormatUint(sess.UserID, 10), ID: uuid.NewString(), Audience: jwt.ClaimStrings{"access"}, Issuer: "starter", IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(exp)}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &accessClaims{RegisteredClaims: claims, SessionID: sess.ID})
	signed, err := token.SignedString(s.key)
	return Tokens{Access: signed, Refresh: raw, Expires: sess.ExpiresAt}, err
}

type accessClaims struct {
	jwt.RegisteredClaims
	SessionID string `json:"sid"`
}

func (s AuthService) Authenticate(ctx context.Context, raw string) (uint64, string, error) {
	var claims accessClaims
	_, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return s.key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer("starter"), jwt.WithAudience("access"), jwt.WithTimeFunc(s.now))
	if err != nil || claims.SessionID == "" {
		return 0, "", model.ErrDenied
	}
	id, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil || id == 0 {
		return 0, "", model.ErrDenied
	}
	if err := s.repo.Active(ctx, claims.SessionID, id, s.now()); err != nil {
		return 0, "", err
	}
	return id, claims.SessionID, nil
}
