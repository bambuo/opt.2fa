package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.json")

	s, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(s.Accounts()); n != 0 {
		t.Fatalf("新库应有 0 个账户，得到 %d", n)
	}

	if err := s.Add(Account{Name: "GitHub", Secret: "JBSWY3DPEHPK3PXP"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(Account{Name: "GitLab", Secret: "JBSWY3DPEHPK3PXP"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(Account{Name: "GitHub", Secret: "JBSWY3DPEHPK3PXP"}); err == nil {
		t.Error("同名账户应被拒绝")
	}
	if err := s.Add(Account{Name: "坏密钥", Secret: "!!"}); err == nil {
		t.Error("无效密钥应被拒绝")
	}

	// 重新加载，验证落盘。
	s2, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := s2.Accounts(); len(got) != 2 || got[0].Name != "GitHub" || got[1].Name != "GitLab" {
		t.Errorf("重载后得到 %+v", got)
	}

	// 文件权限 0600。
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("文件权限 %o，应为 600", perm)
	}

	if err := s2.Remove(0); err != nil {
		t.Fatal(err)
	}
	s3, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := s3.Accounts(); len(got) != 1 || got[0].Name != "GitLab" {
		t.Errorf("删除后得到 %+v", got)
	}
	if err := s3.Remove(5); err == nil {
		t.Error("越界删除应报错")
	}
}
