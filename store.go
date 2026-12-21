package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Store 保存已录入的账户到用户数据目录下的 JSON 文件。
// 所有方法可从任意 goroutine 调用；内部加锁，文件只在主线程读写之外的
// 时机安全落盘（Add/Remove 同步写，量小开销可忽略）。
type Store struct {
	mu       sync.Mutex
	path     string
	accounts []Account
}

// LoadStore 读取账户文件；文件不存在视为空库。
func LoadStore(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, &s.accounts); err != nil {
		return nil, fmt.Errorf("账户文件损坏 %s: %w", path, err)
	}
	return s, nil
}

// Accounts 返回账户的拷贝。
func (s *Store) Accounts() []Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Account, len(s.accounts))
	copy(out, s.accounts)
	return out
}

// Add 追加一个账户并落盘；同名账户会被拒绝。
func (s *Store) Add(a Account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a.Name == "" {
		return fmt.Errorf("账户名为空")
	}
	if _, err := DecodeSecret(a.Secret); err != nil {
		return err
	}
	for _, existing := range s.accounts {
		if existing.Name == a.Name {
			return fmt.Errorf("已有名为 %q 的账户", a.Name)
		}
	}
	s.accounts = append(s.accounts, a)
	if err := s.saveLocked(); err != nil {
		s.accounts = s.accounts[:len(s.accounts)-1] // 落盘失败回滚
		return err
	}
	return nil
}

// Remove 按下标删除账户并落盘。
func (s *Store) Remove(i int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i < 0 || i >= len(s.accounts) {
		return fmt.Errorf("下标越界: %d", i)
	}
	removed := s.accounts[i]
	s.accounts = append(s.accounts[:i], s.accounts[i+1:]...)
	if err := s.saveLocked(); err != nil {
		// 落盘失败回滚。
		tail := append([]Account{removed}, s.accounts[i:]...)
		s.accounts = append(s.accounts[:i:i], tail...)
		return err
	}
	return nil
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.accounts, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	// 0600：文件里是 TOTP 密钥，只给本人读。
	return os.WriteFile(s.path, data, 0o600)
}
