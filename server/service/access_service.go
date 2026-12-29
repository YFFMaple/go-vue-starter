package service

import (
	"context"
	"errors"
	"time"

	"github.com/casbin/casbin/v2"
	casbinmodel "github.com/casbin/casbin/v2/model"

	"starter/common/cache"
	"starter/model"
	"starter/repository"
)

var Forbidden = errors.New("无操作权限")

type AccessService struct {
	repo     repository.SystemRepository
	enforcer *casbin.Enforcer
	options  optionCache
}

const policy = `[request_definition]
r = permission, scope
[policy_definition]
p = permission, scope
[policy_effect]
e = some(where (p.eft == allow))
[matchers]
m = (p.permission == "*" || r.permission == p.permission) && r.scope == p.scope`

func NewAccessService(repo repository.SystemRepository) (*AccessService, error) {
	m, err := casbinmodel.NewModelFromString(policy)
	if err != nil {
		return nil, err
	}
	enforcer, err := casbin.NewEnforcer(m)
	if err != nil {
		return nil, err
	}
	policies := [][]string{{"*", "ALL"}}
	for _, permission := range model.ScopedPermissions() {
		for _, scope := range permission.Scopes {
			policies = append(policies, []string{permission.Code, scope})
		}
	}
	if _, err = enforcer.AddPolicies(policies); err != nil {
		return nil, err
	}
	return &AccessService{repo: repo, enforcer: enforcer,
		options: cache.New[repository.OptionKey, []model.DictionaryOption](128, 5*time.Minute),
	}, nil
}

func (a *AccessService) Run(ctx context.Context, id uint64, permission string, write bool, action func(SystemService) (any, error)) (any, error) {
	var data any
	lockAdmin := false
	switch permission {
	case model.CreateUser, model.ChangeStatus, model.ResetPassword, model.Assign, model.CreateRole, model.EditRole, model.MenuManage:
		lockAdmin = write
	}
	err := a.repo.Transaction(ctx, lockAdmin, func(repo repository.SystemRepository) error {
		actor, err := repo.Profile(ctx, id)
		if err != nil {
			return err
		}
		if permission != "" {
			scopes := actor.Scopes[permission]
			if len(scopes) == 0 {
				return Forbidden
			}
			for _, scope := range scopes {
				allowed, err := a.enforcer.Enforce(permission, scope)
				if err != nil {
					return err
				}
				if !allowed {
					return Forbidden
				}
			}
		}
		data, err = action(SystemService{repo: repo, actor: actor, options: a.options})
		return err
	})
	return data, err
}
