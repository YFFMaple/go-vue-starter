package controller

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"starter/model"
	"starter/service"
)

func registerNotices(api *gin.RouterGroup, handle func(string, endpoint) gin.HandlerFunc) {
	api.GET("/notices", handle(model.NoticeList, notices))
	api.POST("/notices", handle(model.NoticePublish, publishNotice))
	api.PUT("/notices/:id/read", handle(model.NoticeList, markNoticeRead))
}

func notices(c *gin.Context, s service.SystemService) (any, error) {
	var q model.Query
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.Notices(c.Request.Context(), q)
}

func publishNotice(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	d := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10))
	d.DisallowUnknownFields()
	if d.Decode(&body) != nil || d.Decode(new(any)) != io.EOF {
		return nil, inputError("请仅提交通知标题和正文，均为纯文本")
	}
	title, content := strings.TrimSpace(body.Title), strings.TrimSpace(body.Content)
	if title == "" || utf8.RuneCountInString(title) > model.NoticeTitleLimit {
		return nil, inputError("通知标题须为 1 至 120 个字符")
	}
	if content == "" || utf8.RuneCountInString(content) > model.NoticeContentLimit {
		return nil, inputError("通知正文须为 1 至 2000 个字符")
	}
	return s.PublishNotice(c.Request.Context(), title, content)
}

func markNoticeRead(c *gin.Context, s service.SystemService) (any, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return nil, inputError("通知编号必须是正整数")
	}
	return nil, s.MarkNoticeRead(c.Request.Context(), id)
}
