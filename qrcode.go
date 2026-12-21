package main

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"
	qrcode "github.com/skip2/go-qrcode"
)

// OtpauthURI 生成该账户的 otpauth://totp 迁移 URI，手机上的 MFA 工具
// 扫二维码即可导入。
func OtpauthURI(a Account) string {
	q := url.Values{}
	q.Set("secret", strings.ToUpper(StripSecretPadding(a.Secret)))
	if algo := strings.ToUpper(a.Algorithm); algo != "" && algo != "SHA1" {
		q.Set("algorithm", algo)
	}
	if a.Digits == 8 {
		q.Set("digits", "8")
	}
	if p := a.period(); p != 30 {
		q.Set("period", fmt.Sprint(p))
	}
	return "otpauth://totp/" + url.PathEscape(a.Name) + "?" + q.Encode()
}

// StripSecretPadding 去掉 Base32 填充，otpauth URI 里按惯例不带 =。
func StripSecretPadding(s string) string {
	return strings.TrimRight(s, "=")
}

// qrCache 缓存每个账户的二维码图片。内容只随账户变，解码一次即可。
// 主线程访问（视图与增删都在主线程）。
var qrCache = map[string]ui.ImageSource{}

// qrImage 取账户的二维码（缓存解码结果），出错返回 nil。
func qrImage(a Account) ui.ImageSource {
	if _, err := DecodeSecret(a.Secret); err != nil {
		return nil // 密钥无效的账户没有可导入的码
	}
	if img, ok := qrCache[a.Name]; ok {
		return img
	}
	png, err := qrcode.New(OtpauthURI(a), qrcode.Medium)
	if err != nil {
		return nil
	}
	// DisableBorder: 卡片里自带留白，不要二维码的白边。
	png.DisableBorder = true
	pngBytes, err := png.PNG(256)
	if err != nil {
		return nil
	}
	src, err := ui.DecodeImage(pngBytes)
	if err != nil {
		return nil
	}
	qrCache[a.Name] = src
	return src
}
