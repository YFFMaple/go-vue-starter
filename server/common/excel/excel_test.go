package excel

import (
	"archive/zip"
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestTextRoundTrip(t *testing.T) {
	header := []string{"编码", "名称"}
	data, err := Write(header, [][]string{{"001", "=1+2"}, {"", ""}, {"-x", "@岗位"}})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Read(data, header)
	want := []Row{{2, []string{"001", "=1+2"}}, {4, []string{"-x", "@岗位"}}}
	if err != nil || !reflect.DeepEqual(rows, want) {
		t.Fatalf("%v %v", rows, err)
	}
	if _, err = Read(data, []string{"名称", "编码"}); err == nil {
		t.Fatal("wrong header accepted")
	}
}

func TestRejectWorkbook(t *testing.T) {
	for _, tc := range []struct {
		name    string
		change  func(*excelize.File) error
		message string
	}{
		{"formula", func(f *excelize.File) error { return f.SetCellFormula("Sheet1", "A2", "1+1") }, "公式"},
		{"sparse", func(f *excelize.File) error { return f.SetCellStr("Sheet1", "A5002", "x") }, "5000"},
		{"wide", func(f *excelize.File) error { return f.SetCellStr("Sheet1", "B2", "x") }, "列数"},
		{"multiple", func(f *excelize.File) error { _, err := f.NewSheet("extra"); return err }, "单工作表"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := excelize.NewFile()
			defer f.Close()
			if err := f.SetCellStr("Sheet1", "A1", "编码"); err != nil {
				t.Fatal(err)
			}
			if err := tc.change(f); err != nil {
				t.Fatal(err)
			}
			buf, err := f.WriteToBuffer()
			if err != nil {
				t.Fatal(err)
			}
			if _, err = Read(buf.Bytes(), []string{"编码"}); err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatal(err)
			}
		})
	}
}

func TestWorkbookRowLimit(t *testing.T) {
	header := []string{"编码"}
	values := make([][]string, MaxRows)
	for i := range values {
		values[i] = []string{"001"}
	}
	data, err := Write(header, values)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Read(data, header)
	if err != nil || len(rows) != MaxRows || rows[len(rows)-1].Number != MaxRows+1 {
		t.Fatalf("rows=%d, err=%v", len(rows), err)
	}
	if _, err = Write(header, append(values, []string{"002"})); err == nil {
		t.Fatal("oversize export accepted")
	}
}

func TestArchiveLimits(t *testing.T) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, name := range []string{"one", "two"} {
		part, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = part.Write(make([]byte, maxUnzip/2+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(buf.Bytes(), []string{"x"}); err == nil || !strings.Contains(err.Error(), "16 MiB") {
		t.Fatal(err)
	}
	if _, err := Read(make([]byte, MaxBytes+1), []string{"x"}); err == nil || !strings.Contains(err.Error(), "2 MiB") {
		t.Fatal(err)
	}
}
