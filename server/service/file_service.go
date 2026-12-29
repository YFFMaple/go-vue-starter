package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"starter/model"
)

type FileStorage interface {
	Put(context.Context, string, []byte) error
	Open(context.Context, string) (io.ReadCloser, error)
	Delete(context.Context, string) error
}

type FileService struct {
	Access   *AccessService
	Storage  FileStorage
	MaxBytes int64
}

var FileTooLarge = errors.New("文件超过大小限制")

func (s SystemService) Files(ctx context.Context, q model.Query) (model.FilePage, error) {
	return s.repo.Files(ctx, q)
}

func (s FileService) Upload(ctx context.Context, actor uint64, read func() (string, []byte, error)) (model.File, error) {
	var f model.File
	// 先校验权限，避免无权限的请求占用上传缓冲区。
	_, err := s.Access.Run(ctx, actor, model.FileUpload, false, func(SystemService) (any, error) { return nil, nil })
	if err != nil {
		return f, err
	}
	name, data, err := read()
	if err != nil {
		return f, err
	}
	if !model.ValidFileName(name) || len(data) == 0 {
		return f, model.Invalid
	}
	if int64(len(data)) > s.MaxBytes {
		return f, FileTooLarge
	}
	f = model.File{Name: name, Size: int64(len(data)), ObjectKey: uuid.NewString(), UploaderID: actor, CreatedAt: time.Now().UTC(), State: model.FilePending}
	if err = s.Access.repo.ReserveFile(ctx, &f); err != nil {
		return f, err
	}
	putCtx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if err = s.Storage.Put(putCtx, f.ObjectKey, data); err == nil {
		_, err = s.Access.Run(ctx, actor, model.FileUpload, true, func(tx SystemService) (any, error) {
			if err := tx.repo.ChangeFileState(ctx, f.ID, model.FilePending, model.FileReady); err != nil {
				return nil, err
			}
			return nil, tx.audit(ctx, model.FileUpload, f.ID, "上传文件")
		})
	}
	if err == nil {
		f.State = model.FileReady
	} else {
		// 提交结果不确定时，只有仍处于 pending 的对象才可清理。
		cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer stop()
		if s.Access.repo.ChangeFileState(cleanup, f.ID, model.FilePending, model.FileRemoved) == nil {
			s.purge(cleanup, f)
		}
	}
	return f, err
}

func (s FileService) Download(ctx context.Context, actor, id uint64) (model.File, io.ReadCloser, error) {
	var f model.File
	var body io.ReadCloser
	_, err := s.Access.Run(ctx, actor, model.FileDownload, false, func(tx SystemService) (any, error) {
		var err error
		f, err = tx.repo.ReadyFile(ctx, id, false)
		if err != nil {
			return nil, err
		}
		body, err = s.Storage.Open(ctx, f.ObjectKey)
		if err != nil {
			return nil, err
		}
		return nil, tx.audit(ctx, model.FileDownload, id, "授权下载文件")
	})
	if err != nil && body != nil {
		body.Close()
		body = nil
	}
	return f, body, err
}

func (s FileService) Delete(ctx context.Context, actor, id uint64) error {
	var f model.File
	_, err := s.Access.Run(ctx, actor, model.FileDelete, true, func(tx SystemService) (any, error) {
		var err error
		f, err = tx.repo.ReadyFile(ctx, id, true)
		if err != nil {
			return nil, err
		}
		if err = tx.repo.ChangeFileState(ctx, id, model.FileReady, model.FileRemoved); err != nil {
			return nil, err
		}
		return nil, tx.audit(ctx, model.FileDelete, id, "删除文件")
	})
	if err == nil {
		s.purge(ctx, f)
	}
	return err
}

func (s FileService) purge(ctx context.Context, f model.File) {
	err := s.Storage.Delete(ctx, f.ObjectKey)
	if err == nil {
		err = s.Access.repo.ForgetFile(ctx, f)
	}
	if err != nil {
		slog.Warn("文件清理待重试", "id", f.ID, "error", err)
	}
}

func (s FileService) Cleanup(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	var after uint64
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			files, err := s.Access.repo.RemovedFiles(ctx, time.Now().UTC().Add(-time.Hour), after)
			if err != nil {
				slog.Warn("读取待清理文件失败", "error", err)
				continue
			}
			for _, f := range files {
				if ctx.Err() != nil {
					return
				}
				s.purge(ctx, f)
				after = f.ID
			}
			if len(files) < 100 {
				after = 0
			}
		}
	}
}
