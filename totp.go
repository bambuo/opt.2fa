package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"math"
	"strings"
	"time"
)

// Account 是一条已录入的 TOTP 账户。空字段取对应默认值。
type Account struct {
	Name      string `json:"name"`
	Secret    string `json:"secret"`
	Algorithm string `json:"algorithm,omitempty"` // SHA1（默认）、SHA256、SHA512
	Digits    int    `json:"digits,omitempty"`    // 6（默认）或 8
	Period    int    `json:"period,omitempty"`    // 秒，默认 30
}

func (a Account) period() int {
	if a.Period > 0 {
		return a.Period
	}
	return 30
}

func (a Account) digits() int {
	if a.Digits == 8 {
		return 8
	}
	return 6
}

func (a Account) hash() (func() hash.Hash, error) {
	switch strings.ToUpper(a.Algorithm) {
	case "", "SHA1":
		return sha1.New, nil
	case "SHA256":
		return sha256.New, nil
	case "SHA512":
		return sha512.New, nil
	default:
		return nil, fmt.Errorf("不支持的算法 %q", a.Algorithm)
	}
}

// DecodeSecret 清理并解码 base32 密钥，容忍小写、空格与缺失的填充。
func DecodeSecret(s string) ([]byte, error) {
	s = strings.ToUpper(strings.Map(func(r rune) rune {
		switch r {
		case ' ', '-', '\t', '\n', '\r':
			return -1
		}
		return r
	}, s))
	if s == "" {
		return nil, errors.New("密钥为空")
	}
	if n := len(s) % 8; n != 0 {
		s += strings.Repeat("=", 8-n)
	}
	key, err := base32.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, errors.New("密钥格式不对，请确认已完整复制")
	}
	if len(key) == 0 {
		return nil, errors.New("密钥为空")
	}
	return key, nil
}

// TOTP 计算该账户在 now 的验证码，以及当前时间窗剩下的秒数。
func (a Account) TOTP(now time.Time) (code string, remaining int, err error) {
	key, err := DecodeSecret(a.Secret)
	if err != nil {
		return "", 0, err
	}
	h, err := a.hash()
	if err != nil {
		return "", 0, err
	}

	period := a.period()
	counter := uint64(math.Floor(float64(now.Unix()) / float64(period)))

	var mac []byte
	{
		m := hmac.New(h, key)
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], counter)
		m.Write(buf[:])
		mac = m.Sum(nil)
	}

	// RFC 4226 的动态截断。
	offset := mac[len(mac)-1] & 0x0f
	value := binary.BigEndian.Uint32(mac[offset:offset+4]) & 0x7fffffff
	digits := a.digits()
	mod := uint32(1)
	for range digits {
		mod *= 10
	}
	code = fmt.Sprintf("%0*d", digits, value%mod)

	elapsed := int(now.Unix()) % period
	return code, period - elapsed, nil
}

// FormatCode 把验证码写成 3 位一组，如 "123 456"；8 位码为 "1234 5678"。
func FormatCode(code string) string {
	if len(code) == 6 {
		return code[:3] + " " + code[3:]
	}
	if len(code) == 8 {
		return code[:4] + " " + code[4:]
	}
	return code
}
