package controller

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"starter/common/result"
	"starter/model"
	"starter/service"
)

func WithFiles(files service.FileService) gin.HandlerFunc {
	return func(c *gin.Context) { c.Set("fileService", files) }
}

func registerFiles(api *gin.RouterGroup, handle func(string, endpoint) gin.HandlerFunc) {
	api.GET("/files", handle(model.FileList, func(c *gin.Context, s service.SystemService) (any, error) {
		var q model.Query
		if err := bindQuery(c, &q); err != nil {
			return nil, err
		}
		return s.Files(c.Request.Context(), q)
	}))
	api.POST("/files", func(c *gin.Context) {
		s := c.MustGet("fileService").(service.FileService)
		f, err := s.Upload(c.Request.Context(), c.GetUint64("userID"), func() (string, []byte, error) { return readFile(c, s.MaxBytes) })
		if err != nil {
			fileFailure(c, err)
			return
		}
		result.OK(c, f)
	})
	api.GET("/files/:id/download", downloadFile)
	api.DELETE("/files/:id", func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || id == 0 {
			fileFailure(c, BadInput)
			return
		}
		s := c.MustGet("fileService").(service.FileService)
		if err = s.Delete(c.Request.Context(), c.GetUint64("userID"), id); err != nil {
			fileFailure(c, err)
			return
		}
		result.OK(c, nil)
	})
}

func readFile(c *gin.Context, max int64) (string, []byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max+(64<<10))
	reader, err := c.Request.MultipartReader()
	if err != nil {
		return "", nil, BadInput
	}
	part, err := reader.NextRawPart()
	if err != nil || part.FormName() != "file" {
		return "", nil, BadInput
	}
	_, params, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
	if err != nil {
		return "", nil, BadInput
	}
	data, err := io.ReadAll(io.LimitReader(part, max+1))
	if int64(len(data)) > max {
		return "", nil, service.FileTooLarge
	}
	if err != nil {
		return "", nil, BadInput
	}
	if _, err = reader.NextRawPart(); err != io.EOF {
		return "", nil, BadInput
	}
	return params["filename"], data, nil
}

func downloadFile(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		fileFailure(c, BadInput)
		return
	}
	s := c.MustGet("fileService").(service.FileService)
	f, body, err := s.Download(c.Request.Context(), c.GetUint64("userID"), id)
	if err != nil {
		fileFailure(c, err)
		return
	}
	defer body.Close()
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.Name}))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.DataFromReader(http.StatusOK, f.Size, "application/octet-stream", body, nil)
}

func fileFailure(c *gin.Context, err error) {
	if errors.Is(err, BadInput) || errors.Is(err, model.Invalid) {
		result.Fail(c, 400, "INVALID_FILE", "请上传单个非空文件并检查文件名或编号")
		return
	}
	failure(c, err)
}
