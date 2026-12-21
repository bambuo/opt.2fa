package main

import "testing"

func TestParseOtpauthURI(t *testing.T) {
	t.Run("完整参数", func(t *testing.T) {
		a, err := ParseOtpauthURI("otpauth://totp/GitHub:alice%40example.com?secret=JBSWY3DPEHPK3PXP&issuer=GitHub&algorithm=sha256&digits=8&period=60")
		if err != nil {
			t.Fatal(err)
		}
		if a.Name != "GitHub alice@example.com" {
			t.Errorf("Name = %q", a.Name)
		}
		if a.Secret != "JBSWY3DPEHPK3PXP" {
			t.Errorf("Secret = %q", a.Secret)
		}
		if a.Algorithm != "SHA256" || a.Digits != 8 || a.Period != 60 {
			t.Errorf("Algorithm=%q Digits=%d Period=%d", a.Algorithm, a.Digits, a.Period)
		}
	})

	t.Run("默认值", func(t *testing.T) {
		a, err := ParseOtpauthURI("otpauth://totp/alice?secret=jbswy3dpehpk3pxp")
		if err != nil {
			t.Fatal(err)
		}
		if a.Name != "alice" || a.Algorithm != "SHA1" || a.Digits != 6 || a.Period != 30 {
			t.Errorf("%+v", a)
		}
	})

	t.Run("issuer 不在标签里", func(t *testing.T) {
		a, err := ParseOtpauthURI("otpauth://totp/alice?secret=JBSWY3DPEHPK3PXP&issuer=GitLab")
		if err != nil {
			t.Fatal(err)
		}
		if a.Name != "GitLab alice" {
			t.Errorf("Name = %q", a.Name)
		}
	})

	for _, bad := range []string{
		"",
		"https://example.com",
		"otpauth://hotp/alice?secret=JBSWY3DPEHPK3PXP",
		"otpauth://totp/alice",
		"otpauth://totp/alice?secret=!!",
	} {
		if _, err := ParseOtpauthURI(bad); err == nil {
			t.Errorf("ParseOtpauthURI(%q) 应报错", bad)
		}
	}
}
