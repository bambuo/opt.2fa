package main

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

// RFC 6238 附录 B 的测试向量（8 位码）。HMAC 密钥长度须等于哈希
// 输出长度：SHA1 用 20 字节，SHA256 用 32 字节，SHA512 用 64 字节。
// RFC 印刷版 SHA256 的 3 处值有勘误（见 RFC 6238 errata），此处取
// 修正后的值。
func TestTOTPRFC6238(t *testing.T) {
	steps := []int64{59, 1111111109, 1111111111, 1234567890, 2000000000, 20000000000}
	want := map[string][]string{
		"SHA1":   {"94287082", "07081804", "14050471", "89005924", "69279037", "65353130"},
		"SHA256": {"46119246", "68084774", "67062674", "91819424", "90698825", "77737706"},
		"SHA512": {"90693936", "25091201", "99943326", "93441116", "38618901", "47863826"},
	}
	keys := map[string]string{
		"SHA1":   strings.Repeat("1234567890", 2)[:20],
		"SHA256": strings.Repeat("1234567890", 4)[:32],
		"SHA512": strings.Repeat("1234567890", 7)[:64],
	}
	for algo, codes := range want {
		key := keys[algo]
		for i, step := range steps {
			a := Account{Name: "RFC", Secret: keyBase32(key), Algorithm: algo, Digits: 8}
			code, remaining, err := a.TOTP(time.Unix(step, 0))
			if err != nil {
				t.Fatalf("%s T=%d: %v", algo, step, err)
			}
			if code != codes[i] {
				t.Errorf("%s T=%d: got %s, want %s", algo, step, code, codes[i])
			}
			if remaining != 30-int(step%30) {
				t.Errorf("%s T=%d: remaining %d", algo, step, remaining)
			}
		}
	}
}

// 默认值：SHA1、6 位、30 秒。
func TestTOTPDefaults(t *testing.T) {
	a := Account{Secret: keyBase32(strings.Repeat("1234567890", 2))}
	code, remaining, err := a.TOTP(time.Unix(59, 0))
	if err != nil {
		t.Fatal(err)
	}
	if want := "287082"; code != want {
		t.Errorf("6 位码 got %s, want %s", code, want)
	}
	if remaining != 1 {
		t.Errorf("remaining %d, want 1", remaining)
	}
}

func TestDecodeSecret(t *testing.T) {
	raw := "Hello,\u4e16\u754c!123" // 含多字节的原始密钥
	canonical := base32.StdEncoding.EncodeToString([]byte(raw))
	for _, in := range []string{
		canonical,
		strings.ToLower(canonical),                          // 小写
		canonical[:8] + " " + canonical[8:],                 // 空格
		canonical[:4] + "-" + canonical[4:12] + "-" + canonical[12:], // 连字符
	} {
		got, err := DecodeSecret(in)
		if err != nil {
			t.Errorf("DecodeSecret(%q): %v", in, err)
			continue
		}
		if string(got) != raw {
			t.Errorf("DecodeSecret(%q) = %q, want %q", in, got, raw)
		}
	}
	if _, err := DecodeSecret("不是base32!!"); err == nil {
		t.Error("非 Base32 输入应报错")
	}
	if _, err := DecodeSecret(""); err == nil {
		t.Error("空输入应报错")
	}
}

func TestFormatCode(t *testing.T) {
	if got := FormatCode("123456"); got != "123 456" {
		t.Errorf("FormatCode(6) = %q", got)
	}
	if got := FormatCode("12345678"); got != "1234 5678" {
		t.Errorf("FormatCode(8) = %q", got)
	}
}

// keyBase32 把原始密钥编码成录入时用的 Base32 文本。
func keyBase32(key string) string {
	const b32 = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	var out []byte
	var buf int
	var bits uint
	for _, c := range []byte(key) {
		buf = buf<<8 | int(c)
		bits += 8
		for bits >= 5 {
			bits -= 5
			out = append(out, b32[(buf>>bits)&31])
		}
	}
	if bits > 0 {
		out = append(out, b32[(buf<<(5-bits))&31])
	}
	return string(out)
}
