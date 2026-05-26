// Package auth JWT 令牌的生成与验证
// 使用 HMAC-SHA256 签名，Base64URL 编码，24 小时有效期。
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Claims JWT 载荷
type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Iat      int64  `json:"iat"`
	Exp      int64  `json:"exp"`
}

// GenerateToken 创建新的 JWT token
// 格式：Base64URL(header).Base64URL(payload).Base64URL(signature)
// secret 从配置读取，部署时务必更换。
func GenerateToken(userID int64, username, role, secret string) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))

	now := time.Now().Unix()
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		Iat:      now,
		Exp:      now + 24*3600,
	}
	claimsJSON, _ := json.Marshal(claims)
	payload := base64.RawURLEncoding.EncodeToString(claimsJSON)

	sig := sign(header+"."+payload, secret)
	return header + "." + payload + "." + sig, nil
}

// ValidateToken 验证 JWT token 有效性
func ValidateToken(token, secret string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("token 格式错误")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("token header 解码失败")
	}
	var header struct {
		Alg string `json:"alg"`
		Typ string `json:"typ"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, fmt.Errorf("token header 解析失败")
	}
	if header.Alg != "HS256" {
		return nil, fmt.Errorf("不支持的签名算法: %s", header.Alg)
	}

	expected := sign(parts[0]+"."+parts[1], secret)
	if !hmac.Equal([]byte(parts[2]), []byte(expected)) {
		return nil, fmt.Errorf("token 签名无效")
	}

	var claims Claims
	data, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("token payload 解码失败")
	}
	if err := json.Unmarshal(data, &claims); err != nil {
		return nil, fmt.Errorf("token payload 解析失败")
	}

	if time.Now().Unix() > claims.Exp {
		return nil, fmt.Errorf("token 已过期")
	}

	return &claims, nil
}

// sign 用 HMAC-SHA256 签名，JWT_SECRET 为密钥
func sign(data, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
