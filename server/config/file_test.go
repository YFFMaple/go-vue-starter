package config

import "testing"

func TestFileConfiguration(t *testing.T) {
	t.Setenv("FILE_DRIVER", "local")
	for _, value := range []string{"0", "-1", "67108865", "10MB"} {
		t.Setenv("FILE_MAX_BYTES", value)
		if _, err := LoadFiles(); err == nil {
			t.Errorf("accepted limit %q", value)
		}
	}
	t.Setenv("FILE_MAX_BYTES", "1024")
	t.Setenv("FILE_DRIVER", "s3")
	t.Setenv("FILE_S3_BUCKET", "private")
	t.Setenv("FILE_S3_REGION", "us-east-1")
	t.Setenv("FILE_S3_ACCESS_KEY", "test")
	t.Setenv("FILE_S3_SECRET_KEY", "test")
	t.Setenv("FILE_S3_ENDPOINT", "http://user:pass@localhost")
	if _, err := LoadFiles(); err == nil {
		t.Fatal("accepted endpoint with embedded credentials")
	}
	t.Setenv("FILE_S3_ENDPOINT", "http://localhost:9000")
	if cfg, err := LoadFiles(); err != nil || cfg.MaxBytes != 1024 {
		t.Fatalf("invalid S3 configuration or limit override: %v", err)
	}
}
