package config

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
)

type Files struct {
	Driver, Directory                              string
	MaxBytes                                       int64
	Endpoint, Region, Bucket, AccessKey, SecretKey string
}

func LoadFiles() (Files, error) {
	cfg := Files{Driver: os.Getenv("FILE_DRIVER"), Directory: os.Getenv("FILE_DIR"), MaxBytes: 10 << 20}
	if raw := os.Getenv("FILE_MAX_BYTES"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 1 || n > 64<<20 {
			return cfg, errors.New("FILE_MAX_BYTES 应为 1 到 67108864")
		}
		cfg.MaxBytes = n
	}
	switch cfg.Driver {
	case "", "local":
		cfg.Driver = "local"
		if cfg.Directory == "" {
			cfg.Directory = filepath.Join("data", "files")
		}
	case "s3":
		cfg.Endpoint = os.Getenv("FILE_S3_ENDPOINT")
		cfg.Region = os.Getenv("FILE_S3_REGION")
		cfg.Bucket = os.Getenv("FILE_S3_BUCKET")
		cfg.AccessKey = os.Getenv("FILE_S3_ACCESS_KEY")
		cfg.SecretKey = os.Getenv("FILE_S3_SECRET_KEY")
		u, err := url.Parse(cfg.Endpoint)
		if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || cfg.Region == "" || cfg.Bucket == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
			return cfg, errors.New("请检查 FILE_S3_* 配置")
		}
	default:
		return cfg, errors.New("FILE_DRIVER 应为 local 或 s3")
	}
	return cfg, nil
}
