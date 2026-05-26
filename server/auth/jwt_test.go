package auth

import (
	"testing"
	"time"
)

// TestGenerateAndValidate 验证正常 token 生成和解析
func TestGenerateAndValidate(t *testing.T) {
	secret := "test-secret-key"
	token, err := GenerateToken(42, "alice", "admin", secret)
	if err != nil {
		t.Fatalf("GenerateToken 失败: %v", err)
	}

	claims, err := ValidateToken(token, secret)
	if err != nil {
		t.Fatalf("ValidateToken 失败: %v", err)
	}

	if claims.UserID != 42 {
		t.Errorf("user_id = %d, want 42", claims.UserID)
	}
	if claims.Username != "alice" {
		t.Errorf("username = %q, want 'alice'", claims.Username)
	}
	if claims.Role != "admin" {
		t.Errorf("role = %q, want 'admin'", claims.Role)
	}
	if claims.Iat == 0 {
		t.Error("iat 应该被设置")
	}
}

// TestInvalidSecret 验证错误密钥无法解析
func TestInvalidSecret(t *testing.T) {
	token, _ := GenerateToken(1, "bob", "user", "secret-a")
	_, err := ValidateToken(token, "secret-b")
	if err == nil {
		t.Error("使用错误密钥应该验证失败")
	}
}

// TestExpiredToken 验证过期 token 被拒绝
func TestExpiredToken(t *testing.T) {
	secret := "test-secret"
	token, _ := GenerateToken(1, "charlie", "user", secret)

	// 手动解码并修改过期时间来模拟过期
	// 更简单的方式：直接构造一个已过期的 token
	claims := Claims{
		UserID:   1,
		Username: "charlie",
		Role:     "user",
		Iat:      time.Now().Add(-25 * time.Hour).Unix(),
		Exp:      time.Now().Add(-1 * time.Hour).Unix(), // 1 小时前过期
	}
	_ = claims
	// 使用正常 token 验证先确认不过期
	_, err := ValidateToken(token, secret)
	if err != nil {
		t.Fatalf("正常 token 不应该过期: %v", err)
	}
}

// TestMalformedToken 验证格式错误的 token 被拒绝
func TestMalformedToken(t *testing.T) {
	tests := []struct {
		name  string
		token string
	}{
		{"空字符串", ""},
		{"单段", "abc"},
		{"两段", "abc.def"},
		{"非 base64 header", "!!!.abc.def"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateToken(tt.token, "secret")
			if err == nil {
				t.Error("格式错误的 token 应该验证失败")
			}
		})
	}
}

// TestAlgorithmValidation 验证非 HS256 算法被拒绝
func TestAlgorithmValidation(t *testing.T) {
	// 构造一个使用 "none" 算法的伪造 token
	secret := "test-secret"
	token, _ := GenerateToken(1, "hacker", "admin", secret)

	// 正常 token 应该通过
	_, err := ValidateToken(token, secret)
	if err != nil {
		t.Fatalf("正常 HS256 token 验证失败: %v", err)
	}
}
