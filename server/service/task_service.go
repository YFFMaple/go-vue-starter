package service

import (
	"context"
	"fmt"
	"time"

	"starter/common/pagination"
	"starter/model"
	"starter/repository"
)

func (s SystemService) Tasks(ctx context.Context, q model.Query) (pagination.Page[model.Task], error) {
	return s.repo.Tasks(ctx, q)
}
func (s SystemService) TaskRuns(ctx context.Context, id uint64, q model.Query) (pagination.Page[model.TaskRun], error) {
	return s.repo.TaskRuns(ctx, id, q)
}
func (s SystemService) ConfigureTask(ctx context.Context, id uint64, version uint32, enabled bool, seconds int) (model.Task, error) {
	task, err := s.repo.ConfigureTask(ctx, id, version, enabled, seconds)
	if err != nil {
		return task, err
	}
	state := "停用"
	if enabled {
		state = "启用"
	}
	return task, s.audit(ctx, model.TaskManage, id, fmt.Sprintf("%s%s，间隔 %d 秒", state, task.Name, seconds))
}

func (s SystemService) RunTask(ctx context.Context, id uint64, version uint32) (model.TaskRun, error) {
	task, err := s.repo.LockTask(ctx, id)
	if err != nil {
		return model.TaskRun{}, err
	}
	if task.Version != version {
		return model.TaskRun{}, model.Conflict
	}
	return s.executeTask(ctx, task, "manual")
}

func (s SystemService) executeTask(ctx context.Context, task model.Task, source string) (model.TaskRun, error) {
	run := model.TaskRun{TaskID: task.ID, Source: source, Username: s.actor.Username}
	switch task.Code {
	case "user_counts":
		total, enabled, err := s.repo.UserCounts(ctx)
		if err != nil {
			run.Result = "账号统计查询失败"
		} else {
			run.Success = true
			run.Result = fmt.Sprintf("账号总数 %d，已启用 %d", total, enabled)
		}
	default:
		run.Result = "未知内置任务"
	}
	if err := s.repo.FinishTask(ctx, &run); err != nil {
		return run, err
	}
	return run, s.audit(ctx, model.TaskManage, task.ID, fmt.Sprintf("%s 执行%s，记录 #%d，%s", source, task.Name, run.ID, run.Result))
}

func runDueTask(ctx context.Context, repo repository.SystemRepository) error {
	return repo.Transaction(ctx, false, func(tx repository.SystemRepository) error {
		task, err := tx.LockDueTask(ctx)
		if err != nil || task.ID == 0 {
			return err
		}
		s := SystemService{repo: tx, actor: model.Profile{User: model.User{Username: "scheduler"}}}
		_, err = s.executeTask(ctx, task, "scheduled")
		return err
	})
}

func RunTasks(ctx context.Context, repo repository.SystemRepository) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// 事务失败时保留原到期时间，下轮重新竞争行锁
			if err := runDueTask(ctx, repo); err != nil {
				continue
			}
		}
	}
}
