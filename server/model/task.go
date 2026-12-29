package model

import "time"

const (
	TaskList        = "system:task:list"
	TaskManage      = "system:task:manage"
	MinTaskInterval = 10
	MaxTaskInterval = 86400
)

type Task struct {
	ID              uint64     `json:"id,string"`
	Code            string     `json:"code"`
	Name            string     `json:"name"`
	Enabled         bool       `json:"enabled"`
	IntervalSeconds int        `json:"intervalSeconds"`
	NextRunAt       *time.Time `json:"nextRunAt"`
	LastRunAt       *time.Time `json:"lastRunAt"`
	LastSuccess     *bool      `json:"lastSuccess"`
	LastResult      string     `json:"lastResult"`
	Version         uint32     `json:"version"`
}

type TaskRun struct {
	ID         uint64    `json:"id,string"`
	TaskID     uint64    `json:"taskId,string"`
	Source     string    `json:"source"`
	Username   string    `json:"username"`
	FinishedAt time.Time `json:"finishedAt"`
	Success    bool      `json:"success"`
	Result     string    `json:"result"`
}
