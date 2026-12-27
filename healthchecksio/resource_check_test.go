package healthchecksio

import (
	"errors"
	"testing"
)

func TestResourceHealthcheckSensitiveAttributes(t *testing.T) {
	attrs := resourceHealthcheck().CoreConfigSchema().Attributes
	for _, name := range []string{"id", "ping_url", "pause_url"} {
		if attr := attrs[name]; attr == nil || !attr.Sensitive {
			t.Errorf("expected %s to be sensitive", name)
		}
	}
}

func TestRedactCheckID(t *testing.T) {
	err := errors.New("check test-id not found. DELETE https://example.com/checks/test-id >> 404")
	want := "check [redacted] not found. DELETE https://example.com/checks/[redacted] >> 404"
	if got := redactCheckID(err, "test-id"); got != want {
		t.Errorf("redactCheckID() = %q, want %q", got, want)
	}
}

func Test_generateSlugFromName(t *testing.T) {
	type args struct {
		name string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "basic",
			args: args{name: "test"},
			want: "test",
		},
		{
			name: "with spaces",
			args: args{name: "test check"},
			want: "test-check",
		},
		{
			name: "with special characters",
			args: args{name: "test-check!"},
			want: "test-check",
		},
		{
			name: "with multiple spaces",
			args: args{name: "test  check"},
			want: "test-check",
		},
		{
			name: "with multiple special characters",
			args: args{name: "test!-check-123!!"},
			want: "test-check-123",
		},
		{
			name: "with trailing spaces",
			args: args{name: "test check "},
			want: "test-check",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := generateSlugFromName(tt.args.name); got != tt.want {
				t.Errorf("generateSlugFromName() = %v, want %v", got, tt.want)
			}
		})
	}
}
