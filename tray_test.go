package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
)

// 托盘菜单：前三条账户各占一项，带当前验证码徽标；其后是分隔线、
// 打开主窗口与退出。
func TestBuildTrayItems(t *testing.T) {
	accounts := []Account{
		{Name: "GitHub", Secret: fixedSecret},
		{Name: "GitLab", Secret: fixedSecret},
		{Name: "AWS", Secret: fixedSecret},
		{Name: "第四个不显示", Secret: fixedSecret},
		{Name: "第五个不显示", Secret: fixedSecret},
	}
	items, rows := buildTrayItems(accounts, func() {})

	if len(rows) != trayCount {
		t.Fatalf("rows = %d, want %d", len(rows), trayCount)
	}
	for i, item := range rows {
		if item.Label != accounts[i].Name {
			t.Errorf("rows[%d].Label = %q, want %q", i, item.Label, accounts[i].Name)
		}
		// 徽标是当前验证码，三位一组。
		code, _, err := accounts[i].TOTP(time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if item.Badge != FormatCode(code) {
			t.Errorf("rows[%d].Badge = %q, want %q", i, item.Badge, FormatCode(code))
		}
	}
	// 前三项 + 分隔线 + 打开主窗口 + 退出。
	if len(items) != trayCount+3 {
		t.Fatalf("items = %d, want %d", len(items), trayCount+3)
	}
	tail := items[len(items)-3:]
	if tail[0].Type != mygo.MenuItemSeparator {
		t.Errorf("倒数第三项应是分隔线，got type %v", tail[0].Type)
	}
	if tail[1].Label != "打开主窗口" || tail[2].Label != "退出" || tail[2].Role != mygo.RoleQuit {
		t.Errorf("末尾两项应是打开主窗口与退出: %q %q", tail[1].Label, tail[2].Label)
	}
	// 第四个账户不进菜单。
	for _, item := range items {
		if strings.Contains(item.Label, "不显示") {
			t.Errorf("第四个账户不应出现在托盘菜单: %q", item.Label)
		}
	}
}

func TestBuildTrayItemsEmpty(t *testing.T) {
	items, rows := buildTrayItems(nil, func() {})
	if len(rows) != 0 {
		t.Errorf("无账户时 rows 应为空, got %d", len(rows))
	}
	if len(items) != 4 {
		t.Fatalf("items = %d, want 4", len(items))
	}
	if !items[0].Disabled || !strings.Contains(items[0].Label, "暂无账户") {
		t.Errorf("第一项应是禁用的提示: %+v", items[0])
	}
}

func TestBadgeForBadSecret(t *testing.T) {
	if got := badgeFor(Account{Secret: "!!"}, time.Now()); got != "— —" {
		t.Errorf("坏密钥徽标 = %q", got)
	}
}
