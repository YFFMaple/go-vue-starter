package service

import (
	"context"
	"time"

	"starter/model"
)

func (s SystemService) Notices(ctx context.Context, q model.Query) (model.NoticePage, error) {
	return s.repo.Notices(ctx, s.actor.ID, q)
}

func (s SystemService) PublishNotice(ctx context.Context, title, content string) (model.Notice, error) {
	notice := model.Notice{Title: title, Content: content, PublisherID: s.actor.ID, CreatedAt: time.Now().UTC().Truncate(time.Microsecond)}
	if err := s.repo.CreateNotice(ctx, &notice); err != nil {
		return notice, err
	}
	return notice, s.audit(ctx, model.NoticePublish, notice.ID, "发布全员站内通知")
}

func (s SystemService) MarkNoticeRead(ctx context.Context, id uint64) error {
	return s.repo.MarkNoticeRead(ctx, id, s.actor.ID)
}
