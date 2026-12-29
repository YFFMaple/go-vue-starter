package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
	"starter/model"
)

func (s SystemService) UpdateNickname(ctx context.Context, nickname string) error {
	nickname = strings.TrimSpace(nickname)
	if nickname == "" {
		return model.Invalid
	}
	changed, err := s.repo.UpdateNickname(ctx, s.actor.ID, nickname)
	if err != nil || !changed {
		return err
	}
	return s.audit(ctx, model.UpdateNickname, s.actor.ID, "修改本人昵称")
}

func (s SystemService) ChangePassword(ctx context.Context, old, next string) error {
	if len(old) > 72 {
		return model.WrongPassword
	}
	u, err := s.repo.LockCredentials(ctx, s.actor.ID)
	if err != nil {
		return err
	}
	if u.Status != 1 || bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(old)) != nil {
		return model.WrongPassword
	}
	if old == next {
		return model.SamePassword
	}
	return s.savePassword(ctx, u.ID, next, model.ChangePassword, "本人修改密码")
}

func (s SystemService) ResetPassword(ctx context.Context, id uint64, next string) error {
	if id == s.actor.ID {
		return model.SelfReset
	}
	if _, err := s.repo.LockCredentials(ctx, id); err != nil {
		return err
	}
	return s.savePassword(ctx, id, next, model.ResetPassword, "管理员重置密码")
}

func (s SystemService) savePassword(ctx context.Context, id uint64, next, action, detail string) error {
	if len(next) > 72 || utf8.RuneCountInString(next) < 8 {
		return model.InvalidPassword
	}
	digest, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err = s.repo.SetPassword(ctx, id, string(digest)); err != nil {
		return err
	}
	return s.audit(ctx, action, id, detail)
}

func (s SystemService) LoginLogs(ctx context.Context, q model.LoginQuery) (model.LoginPage, error) {
	return s.repo.LoginLogs(ctx, q)
}
