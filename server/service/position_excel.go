package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"starter/common/excel"
	"starter/model"
)

var positionHeader = []string{"岗位编码", "岗位名称", "排序"}

type PositionImportResult struct {
	Imported int `json:"imported"`
}

func PositionTemplate() ([]byte, error) { return excel.Write(positionHeader, nil) }

func (s SystemService) ImportPositions(ctx context.Context, data []byte) (PositionImportResult, error) {
	rows, err := excel.Read(data, positionHeader)
	if err != nil {
		return PositionImportResult{}, err
	}
	positions := make([]model.Position, 0, len(rows))
	codes, names := map[string]int{}, map[string]int{}
	for _, row := range rows {
		order, err := strconv.ParseUint(row.Values[2], 10, 16)
		p := model.Position{Code: row.Values[0], Name: row.Values[1], SortOrder: int(order), Version: 1}
		if err != nil || !p.Normalize() {
			return PositionImportResult{}, excel.InputError(fmt.Sprintf("第 %d 行请检查岗位编码、名称和排序（0–9999 的整数）", row.Number))
		}
		code, name := strings.ToLower(p.Code), strings.ToLower(p.Name)
		if first := codes[code]; first != 0 {
			return PositionImportResult{}, excel.InputError(fmt.Sprintf("第 %d 行岗位编码与第 %d 行重复", row.Number, first))
		}
		if first := names[name]; first != 0 {
			return PositionImportResult{}, excel.InputError(fmt.Sprintf("第 %d 行岗位名称与第 %d 行重复", row.Number, first))
		}
		codes[code], names[name] = row.Number, row.Number
		positions = append(positions, p)
	}
	if err = s.repo.InsertPositions(ctx, positions); err != nil {
		return PositionImportResult{}, err
	}
	if err = s.audit(ctx, model.PositionManage, s.actor.ID, fmt.Sprintf("导入新增 %d 个岗位", len(positions))); err != nil {
		return PositionImportResult{}, err
	}
	return PositionImportResult{Imported: len(positions)}, nil
}

func (s SystemService) ExportPositions(ctx context.Context, keyword string) ([]byte, error) {
	page, err := s.Positions(ctx, model.Query{Keyword: keyword, PageNum: 1, PageSize: excel.MaxRows})
	if err != nil {
		return nil, err
	}
	if page.Total > excel.MaxRows {
		return nil, model.ExportLimit
	}
	records := make([][]string, 0, len(page.Records))
	for _, p := range page.Records {
		records = append(records, []string{p.Code, p.Name, strconv.Itoa(p.SortOrder)})
	}
	data, err := excel.Write(positionHeader, records)
	if err != nil {
		return nil, err
	}
	if err = s.audit(ctx, model.PositionList, s.actor.ID, fmt.Sprintf("导出 %d 个岗位", len(records))); err != nil {
		return nil, err
	}
	return data, nil
}
