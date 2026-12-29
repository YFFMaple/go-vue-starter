package repository

import (
	"context"
	"time"

	"starter/common/pagination"
	"starter/common/query"
	"starter/model"
)

func (r SystemRepository) Tasks(ctx context.Context, q model.Query) (pagination.Page[model.Task], error) {
	db := r.DB.WithContext(ctx).Table("sys_task")
	db = query.Contains(db, q.Keyword, "name", "code")
	return query.Paginate[model.Task](db, q, "*", "id")
}

func (r SystemRepository) TaskRuns(ctx context.Context, id uint64, q model.Query) (pagination.Page[model.TaskRun], error) {
	db := r.DB.WithContext(ctx).Table("sys_task_run").Where("task_id=?", id)
	db = query.Contains(db, q.Keyword, "username", "result")
	return query.Paginate[model.TaskRun](db, q, "*", "id DESC")
}

func (r SystemRepository) ConfigureTask(ctx context.Context, id uint64, version uint32, enabled bool, seconds int) (model.Task, error) {
	var task model.Task
	db := r.DB.WithContext(ctx)
	res := db.Exec(`UPDATE sys_task SET enabled=?,interval_seconds=?,next_run_at=IF(?,TIMESTAMPADD(SECOND,?,UTC_TIMESTAMP(3)),NULL),version=version+1 WHERE id=? AND version=?`, enabled, seconds, enabled, seconds, id, version)
	if err := versionResult(res); err != nil {
		return task, err
	}
	err := db.Table("sys_task").Where("id=?", id).Take(&task).Error
	return task, err
}

func (r SystemRepository) LockTask(ctx context.Context, id uint64) (model.Task, error) {
	var task model.Task
	err := r.DB.WithContext(ctx).Raw("SELECT * FROM sys_task WHERE id=? FOR UPDATE", id).Scan(&task).Error
	if err == nil && task.ID == 0 {
		return task, model.Missing
	}
	return task, err
}

func (r SystemRepository) LockDueTask(ctx context.Context) (model.Task, error) {
	var task model.Task
	err := r.DB.WithContext(ctx).Raw(`SELECT * FROM sys_task WHERE enabled=1 AND next_run_at<=UTC_TIMESTAMP(3) ORDER BY next_run_at,id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&task).Error
	return task, err
}

func (r SystemRepository) UserCounts(ctx context.Context) (int64, int64, error) {
	var total, enabled int64
	err := r.DB.WithContext(ctx).Raw("SELECT COUNT(*),COUNT(CASE WHEN status=1 THEN 1 END) FROM sys_user").Row().Scan(&total, &enabled)
	return total, enabled, err
}

func (r SystemRepository) FinishTask(ctx context.Context, run *model.TaskRun) error {
	db := r.DB.WithContext(ctx)
	var finished time.Time
	if err := db.Raw("SELECT UTC_TIMESTAMP(3)").Row().Scan(&finished); err != nil {
		return err
	}
	run.FinishedAt = finished
	if err := db.Table("sys_task_run").Create(run).Error; err != nil {
		return err
	}
	return db.Exec(`UPDATE sys_task SET last_run_at=?,last_success=?,last_result=?,version=version+1,
 next_run_at=IF(enabled,TIMESTAMPADD(SECOND,interval_seconds,?),NULL) WHERE id=?`, finished, run.Success, run.Result, finished, run.TaskID).Error
}
