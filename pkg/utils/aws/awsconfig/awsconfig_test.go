package awsconfig

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/config"
)

// TestLoad does not run in parallel: t.Setenv isolates it from the caller's AWS settings.
func TestLoad(t *testing.T) {
	t.Setenv("AWS_CONFIG_FILE", "/nonexistent/config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/nonexistent/credentials")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_REGION", "eu-west-1")

	tests := []struct {
		name       string
		region     string
		profile    string
		wantRegion string
		wantErr    bool
	}{
		{name: "sets region", region: "ap-northeast-1", wantRegion: "ap-northeast-1"},
		{name: "empty region keeps the sdk default", wantRegion: "eu-west-1"},
		{name: "unknown profile returns wrapped error", profile: "no-such-profile", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load(t.Context(), tt.region, tt.profile)
			if tt.wantErr {
				var notExist config.SharedConfigProfileNotExistError
				if !errors.As(err, &notExist) {
					t.Fatalf("Load(%q, %q) error = %v, want SharedConfigProfileNotExistError", tt.region, tt.profile, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load(%q, %q) unexpected error: %v", tt.region, tt.profile, err)
			}
			if cfg.Region != tt.wantRegion {
				t.Fatalf("Load(%q, %q) region = %q, want %q", tt.region, tt.profile, cfg.Region, tt.wantRegion)
			}
		})
	}
}
