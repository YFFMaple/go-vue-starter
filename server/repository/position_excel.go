package repository

import (
	"context"

	"starter/common/query"
	"starter/model"
)

func (s SystemRepository) InsertPositions(ctx context.Context, positions []model.Position) error {
	return s.DB.WithContext(ctx).Table("sys_position").CreateInBatches(&positions, query.BatchSize).Error
}
