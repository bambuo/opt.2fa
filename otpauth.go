package main

import (
	"fmt"
	"net/url"
	"strings"
)

// ParseOtpauthURI 解析 otpauth://totp/... 迁移 URI。
// 直接粘贴服务商给的二维码内容也能录入，不必只填裸 Base32 密钥。
func ParseOtpauthURI(raw string) (Account, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return Account{}, fmt.Errorf("不是有效的 URI: %w", err)
	}
	if u.Scheme != "otpauth" || u.Host != "totp" {
		return Account{}, fmt.Errorf("不是 otpauth://totp/ URI")
	}

	label, err := url.PathUnescape(strings.TrimPrefix(u.Path, "/"))
	if err != nil || label == "" {
		return Account{}, fmt.Errorf("URI 缺少账户标签")
	}
	q := u.Query()
	secret := strings.ToUpper(strings.TrimSpace(q.Get("secret")))
	if secret == "" {
		return Account{}, fmt.Errorf("URI 缺少 secret 参数")
	}

	name := label
	if issuer := q.Get("issuer"); issuer != "" {
		// "GitHub:alice@example.com" → 显示 "GitHub alice@example.com"
		if prefix, _, found := strings.Cut(label, ":"); found && strings.TrimSpace(prefix) == issuer {
			name = issuer + " " + strings.TrimSpace(strings.TrimPrefix(label, prefix+":"))
		} else {
			name = issuer + " " + label
		}
	}

	a := Account{
		Name:      strings.TrimSpace(name),
		Secret:    secret,
		Algorithm: strings.ToUpper(q.Get("algorithm")),
	}
	if a.Algorithm == "" {
		a.Algorithm = "SHA1"
	}
	switch d := q.Get("digits"); d {
	case "8":
		a.Digits = 8
	default:
		a.Digits = 6
	}
	if p := q.Get("period"); p != "" {
		if n := parseInt(p); n > 0 {
			a.Period = n
		}
	}
	if a.Period == 0 {
		a.Period = 30
	}
	// 先验一次密钥能否解码，尽早给出可读的错误。
	if _, err := DecodeSecret(a.Secret); err != nil {
		return Account{}, err
	}
	return a, nil
}

// parseInt 解析十进制正整数，失败返回 0。
func parseInt(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}
