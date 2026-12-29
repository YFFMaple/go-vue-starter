package controller

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"starter/model"
	"starter/service"
)

func TestFileMultipart(t *testing.T) {
	for _, tc := range []struct {
		name, data string
		extra      bool
		want       error
	}{
		{"资料.txt", "123", false, nil}, {"file", "1234", false, service.FileTooLarge}, {"file", "1", true, BadInput}, {"../bad.txt", "1", false, nil},
	} {
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)
		part, err := writer.CreateFormFile("file", tc.name)
		if err != nil {
			t.Fatal(err)
		}
		part.Write([]byte(tc.data))
		if tc.extra {
			writer.WriteField("more", "1")
		}
		writer.Close()
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("POST", "/files", &buf)
		c.Request.Header.Set("Content-Type", writer.FormDataContentType())
		name, data, err := readFile(c, 3)
		if err != tc.want || (err == nil && (name != tc.name || string(data) != tc.data)) {
			t.Fatalf("%q %q %v", name, data, err)
		}
	}
}

func TestFileNames(t *testing.T) {
	if !model.ValidFileName("会议 01.txt") {
		t.Fatal("rejected valid name")
	}
	for _, name := range []string{"", "../bad", `..\bad`, "NUL.txt", "a\r\nb", "a\u202eb", "a:b", ".", "..", "a.", strings.Repeat("名", 86)} {
		if model.ValidFileName(name) {
			t.Errorf("accepted %q", name)
		}
	}
}
