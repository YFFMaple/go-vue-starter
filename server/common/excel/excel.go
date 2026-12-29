package excel

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/xuri/excelize/v2"
)

const (
	MIME     = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	MaxBytes = 2 << 20
	MaxRows  = 5000
	maxUnzip = 16 << 20
)

type InputError string

func (e InputError) Error() string { return string(e) }

const invalid InputError = "请上传完整、未加密的单工作表 xlsx 文件"

type Row struct {
	Number int
	Values []string
}

// Write uses explicit string cells so user text cannot become an Excel formula.
func Write(header []string, records [][]string) ([]byte, error) {
	if len(records) > MaxRows {
		return nil, fmt.Errorf("超过 %d 行", MaxRows)
	}
	f := excelize.NewFile()
	defer f.Close()
	sheet := f.GetSheetName(0)
	last, err := excelize.ColumnNumberToName(len(header))
	if err != nil {
		return nil, err
	}
	if err = f.SetColWidth(sheet, "A", last, 24); err != nil {
		return nil, err
	}
	for i := 0; i <= len(records); i++ {
		values := header
		if i > 0 {
			values = records[i-1]
		}
		if len(values) != len(header) {
			return nil, fmt.Errorf("第 %d 行列数错误", i+1)
		}
		for j, value := range values {
			cell, err := excelize.CoordinatesToCellName(j+1, i+1)
			if err != nil {
				return nil, err
			}
			if err = f.SetCellStr(sheet, cell, value); err != nil {
				return nil, err
			}
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func Read(data []byte, header []string) ([]Row, error) {
	if len(data) > MaxBytes {
		return nil, InputError("文件不能超过 2 MiB")
	}
	if err := inspect(data, len(header)); err != nil {
		return nil, err
	}
	opts := excelize.Options{UnzipSizeLimit: maxUnzip, UnzipXMLSizeLimit: maxUnzip, RawCellValue: true}
	f, err := excelize.OpenReader(bytes.NewReader(data), opts)
	if err != nil {
		return nil, invalid
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) != 1 {
		return nil, invalid
	}
	rows, err := f.Rows(sheets[0])
	if err != nil {
		return nil, invalid
	}
	defer rows.Close()
	var result []Row
	for n := 1; rows.Next(); n++ {
		if n > MaxRows+1 {
			return nil, tooMany
		}
		values, err := rows.Columns(opts)
		if err != nil {
			return nil, invalid
		}
		for j := range values {
			values[j] = strings.TrimSpace(values[j])
		}
		if n == 1 {
			if !slices.Equal(values, header) {
				return nil, InputError("请使用模板表头并保留列顺序：" + strings.Join(header, "、"))
			}
			continue
		}
		if len(values) > len(header) {
			return nil, InputError(fmt.Sprintf("第 %d 行超出模板列数", n))
		}
		if !slices.ContainsFunc(values, func(s string) bool { return s != "" }) {
			continue
		}
		for len(values) < len(header) {
			values = append(values, "")
		}
		result = append(result, Row{Number: n, Values: values})
	}
	if rows.Error() != nil {
		return nil, invalid
	}
	if len(result) == 0 {
		return nil, InputError("请在表头下填写数据")
	}
	return result, nil
}

const tooMany InputError = "表头后最多允许 5000 行（含空行）"

// Check actual decompressed bytes and formula elements before reading cached cell values.
func inspect(data []byte, width int) error {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) > 256 {
		return invalid
	}
	remaining := int64(maxUnzip)
	seen := map[string]bool{}
	for _, part := range z.File {
		name := strings.ToLower(part.Name)
		if seen[name] || strings.HasSuffix(name, "vbaproject.bin") {
			return invalid
		}
		seen[name] = true
		if part.UncompressedSize64 > uint64(remaining) {
			return InputError("解压后不能超过 16 MiB")
		}
		r, err := part.Open()
		if err != nil {
			return invalid
		}
		body, err := io.ReadAll(io.LimitReader(r, remaining+1))
		r.Close()
		remaining -= int64(len(body))
		if err != nil || remaining < 0 {
			return invalid
		}
		if strings.HasSuffix(name, ".xml") {
			if err = inspectXML(body, width); err != nil {
				return err
			}
		}
	}
	if !seen["[content_types].xml"] || !seen["xl/workbook.xml"] {
		return invalid
	}
	return nil
}

func inspectXML(body []byte, width int) error {
	decoder := xml.NewDecoder(bytes.NewReader(body))
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return invalid
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		switch start.Name.Local {
		case "f":
			return InputError("请删除公式或粘贴为值后导入")
		case "c":
			for _, attr := range start.Attr {
				if attr.Name.Local != "r" {
					continue
				}
				col, row, err := excelize.CellNameToCoordinates(attr.Value)
				if err != nil {
					return invalid
				}
				if row > MaxRows+1 {
					return tooMany
				}
				if col > width {
					return InputError(fmt.Sprintf("第 %d 行超出模板列数", row))
				}
			}
		}
	}
}
