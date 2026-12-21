package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// newTestApp 建一个临时目录里的应用状态与视图测试器。
func newTestApp(t *testing.T) (*app, *ui.Tester) {
	t.Helper()
	store, err := LoadStore(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a := &app{store: store}
	return a, ui.NewTester(a.view, 460, 540)
}

// fixedSecret 是 "hello" 的 Base32，其 TOTP(59s) = 287082。
const fixedSecret = "NBSWY3DP"

func TestAddAndShow(t *testing.T) {
	a, tt := newTestApp(t)

	if err := tt.Click("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Type("GitHub")
	if err := tt.Click("密钥"); err != nil {
		t.Fatal(err)
	}
	tt.Type(fixedSecret)
	if err := tt.Click("添加"); err != nil {
		t.Fatal(err)
	}

	// 卡片出现：账户名、格式化验证码、倒计时秒数。
	acc := a.store.Accounts()
	if len(acc) != 1 || acc[0].Name != "GitHub" {
		t.Fatalf("账户未入库: %+v", acc)
	}
	code, _, err := acc[0].TOTP(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("GitHub") || !tt.HasText(FormatCode(code)) {
		t.Errorf("卡片未显示，texts = %q", tt.Texts())
	}
	if !tt.HasText("已添加 GitHub") {
		t.Errorf("没有成功提示，texts = %q", tt.Texts())
	}
	// 表单清空，错误栏不显示。
	if a.draftName != "" || a.draftSecret != "" || a.formErr != "" {
		t.Errorf("表单未清空: %q %q %q", a.draftName, a.draftSecret, a.formErr)
	}
}

func TestAddOtpauthURI(t *testing.T) {
	a, tt := newTestApp(t)

	if err := tt.Click("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Type("工作号")
	if err := tt.Click("密钥"); err != nil {
		t.Fatal(err)
	}
	tt.Type("otpauth://totp/GitHub:me%40x.com?secret=" + fixedSecret + "&issuer=GitHub")
	if err := tt.Click("添加"); err != nil {
		t.Fatal(err)
	}

	acc := a.store.Accounts()
	if len(acc) != 1 {
		t.Fatalf("账户未入库: %+v", acc)
	}
	// 手填的名称优先于 URI 里的标签。
	if acc[0].Name != "工作号" {
		t.Errorf("Name = %q", acc[0].Name)
	}
}

func TestAddBadSecret(t *testing.T) {
	a, tt := newTestApp(t)

	if err := tt.Click("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Type("坏密钥账户")
	if err := tt.Click("密钥"); err != nil {
		t.Fatal(err)
	}
	tt.Type("没有密钥!!")
	if err := tt.Click("添加"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("密钥格式不对，请确认已完整复制") {
		t.Errorf("没有密钥错误提示，texts = %q", tt.Texts())
	}
	if len(a.store.Accounts()) != 0 {
		t.Error("坏密钥不应入库")
	}
}

func TestDelete(t *testing.T) {
	a, tt := newTestApp(t)
	a.store.Add(Account{Name: "GitHub", Secret: fixedSecret})
	tt.Advance(time.Second) // 让视图看到新账户

	if !tt.HasText("GitHub") {
		t.Fatalf("卡片未显示，texts = %q", tt.Texts())
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	if n := len(a.store.Accounts()); n != 0 {
		t.Errorf("删除后还有 %d 个账户", n)
	}
}

func TestCopyButton(t *testing.T) {
	a, tt := newTestApp(t)
	a.store.Add(Account{Name: "GitHub", Secret: fixedSecret})
	tt.Advance(time.Second)

	code, _, err := a.store.Accounts()[0].TOTP(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != code {
		t.Errorf("剪贴板 = %q, want 验证码 %q", got, code)
	}
	if !tt.HasText("已复制 GitHub "+FormatCode(code)) {
		t.Errorf("没有复制提示，texts = %q", tt.Texts())
	}
}

// Store.Add 会拒绝坏密钥，所以直接写文件模拟"库里的密钥坏了"
// （手改过 accounts.json，或导入的账户算法不受支持）。
func TestBadSecretCard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.json")
	body := `[{"name":"坏密钥","secret":"!!","algorithm":"SHA1","digits":6,"period":30}]`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	a := &app{store: store}
	tt := ui.NewTester(a.view, 460, 540)
	tt.Advance(time.Second)

	if !tt.HasText("密钥无效") {
		t.Errorf("坏密钥卡片未标记，texts = %q", tt.Texts())
	}
	// 坏密钥没有复制按钮。
	for _, text := range tt.Texts() {
		if strings.Contains(text, "已复制") {
			t.Errorf("坏密钥不应可复制: %q", text)
		}
	}
}
