package proxy

import (
	"testing"
)

// TestBuildURL 验证 URL 拼接和版本号去重逻辑
func TestBuildURL(t *testing.T) {
	tests := []struct {
		name     string
		baseURL  string
		endpoint string
		want     string
	}{
		{
			name:     "基础拼接",
			baseURL:  "https://api.openai.com",
			endpoint: "/v1/chat/completions",
			want:     "https://api.openai.com/v1/chat/completions",
		},
		{
			name:     "baseURL 已含相同版本号",
			baseURL:  "https://api.openai.com/v1",
			endpoint: "/v1/chat/completions",
			want:     "https://api.openai.com/v1/chat/completions",
		},
		{
			name:     "baseURL 尾部斜杠",
			baseURL:  "https://api.openai.com/v1/",
			endpoint: "/v1/chat/completions",
			want:     "https://api.openai.com/v1/chat/completions",
		},
		{
			name:     "endpoint 无前导斜杠",
			baseURL:  "https://api.example.com",
			endpoint: "v1/messages",
			want:     "https://api.example.com/v1/messages",
		},
		{
			name:     "baseURL 含不同版本号",
			baseURL:  "https://api.example.com/v2",
			endpoint: "/v1/messages",
			want:     "https://api.example.com/v2/messages",
		},
		{
			name:     "无版本号的 endpoint",
			baseURL:  "https://api.example.com/v1",
			endpoint: "/chat/completions",
			want:     "https://api.example.com/v1/chat/completions",
		},
		{
			name:     "自定义路径前缀",
			baseURL:  "https://proxy.internal/ai/v1",
			endpoint: "/v1/chat/completions",
			want:     "https://proxy.internal/ai/v1/chat/completions",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildURL(tt.baseURL, tt.endpoint)
			if err != nil {
				t.Fatalf("buildURL 返回错误: %v", err)
			}
			if got != tt.want {
				t.Errorf("buildURL(%q, %q) = %q, want %q", tt.baseURL, tt.endpoint, got, tt.want)
			}
		})
	}
}

// TestIsVersionSegment 验证版本号段识别
func TestIsVersionSegment(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"v1", true},
		{"v2", true},
		{"v10", true},
		{"v", false},
		{"V1", false},
		{"v1beta", false},
		{"api", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := isVersionSegment(tt.input); got != tt.want {
				t.Errorf("isVersionSegment(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
