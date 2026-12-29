package model

import "time"

const AuditList = "system:audit:list"

type AuditLog struct {
	ID        uint64    `json:"id,string"`
	ActorID   uint64    `json:"actorId,string"`
	Username  string    `json:"username"`
	Action    string    `json:"action"`
	TargetID  uint64    `json:"targetId,string"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"createdAt"`
}
