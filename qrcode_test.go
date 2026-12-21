package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestOtpauthURI(t *testing.T) {
	a := Account{Name: "GitHub alice", Secret: "JBSWY3DPEHPK3PXP="}
	got := OtpauthURI(a)
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "otpauth" || u.Host != "totp" {
		t.Errorf("URI = %q", got)
	}
	if label, _ := url.PathUnescape(strings.TrimPrefix(u.Path, "/")); label != "GitHub alice" {
		t.Errorf("标签 = %q", label)
	}
	if q := u.Query(); q.Get("secret") != strings.TrimRight(a.Secret, "=") {
		t.Errorf("secret = %q，不应带填充符", q.Get("secret"))
	}
	// 默认参数不写入，URI 保持短。
	for _, key := range []string{"algorithm", "digits", "period"} {
		if q := u.Query(); q.Has(key) {
			t.Errorf("默认参数 %s 不应出现", key)
		}
	}

	// 非默认参数要写全，手机扫码后行为一致。
	b := Account{Name: "x", Secret: "JBSWY3DPEHPK3PXP", Algorithm: "sha256", Digits: 8, Period: 60}
	u2, _ := url.Parse(OtpauthURI(b))
	q2 := u2.Query()
	if q2.Get("algorithm") != "SHA256" || q2.Get("digits") != "8" || q2.Get("period") != "60" {
		t.Errorf("非默认参数缺失: %v", q2)
	}

	// 生成的 URI 要能被自己的解析器吃回来（往返）。
	if round, err := ParseOtpauthURI(got); err != nil {
		t.Fatalf("ParseOtpauthURI: %v", err)
	} else if round.Name != a.Name || round.Secret != strings.TrimRight(a.Secret, "=") {
		t.Errorf("往返不一致: %+v", round)
	}
}

func TestQRImage(t *testing.T) {
	a := Account{Name: "GitHub", Secret: "JBSWY3DPEHPK3PXP"}
	if qrImage(a) == nil {
		t.Fatal("二维码生成失败")
	}
	if qrImage(a) == nil {
		t.Fatal("缓存读取失败")
	}
	if qrImage(Account{Name: "坏", Secret: "!!"}) != nil {
		t.Error("坏密钥不应生成二维码")
	}
}
