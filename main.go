package main

import (
	_ "embed"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed resources/tray.png
var trayIcon []byte

const trayCount = 3 // 托盘菜单显示前几个验证码

// app 是应用状态：账户库、主窗口与托盘。跨构建持有的只有这些；
// 窗口里的元素值从不在帧之间保存。
type app struct {
	store *Store
	win   *mygo.Window
	tray  *mygo.Tray

	// 托盘菜单前三条的菜单项，每秒刷新徽标时更新它们。
	trayRows []*mygo.MenuItem

	draftName   string // 录入表单草稿
	draftSecret string
	formErr     string
	qrZoom      map[string]*bool // 每个账户的二维码放大面板开关

	quitting bool // OnBeforeQuit 与 OnClose 都在主线程运行
}

func main() {
	a := &app{}

	// 菜单栏工具：不占 Dock（macOS），窗口关了缩到托盘。
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)

	mygo.App.WhenReady(func() {
		dir, err := mygo.App.Path(mygo.PathUserData)
		if err != nil {
			log.Fatal(err)
		}
		a.store, err = LoadStore(filepath.Join(dir, "accounts.json"))
		if err != nil {
			log.Fatal(err)
		}

		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "OTP 2FA 验证码",
			Width:     380,
			Height:    540,
			MinWidth:  380, // 默认宽度即最小宽度，不允许再窄
			MinHeight: 400,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		// 点关闭缩到托盘，真退出时才放行。
		a.win.OnClose(func(e *mygo.CloseEvent) {
			if !a.quitting {
				e.PreventDefault()
				a.win.Hide()
			}
		})
		mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true })

		a.setupTray()
		go a.tickLoop()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// setupTray 建托盘图标并填充菜单。
func (a *app) setupTray() {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "main",
		Icon:           trayIcon,
		IconIsTemplate: true,
		ToolTip:        "OTP 2FA 验证码",
	})
	if err != nil {
		log.Println("tray:", err)
		return
	}
	a.tray = tray
	a.refreshTray()
}

// refreshTray 重建托盘菜单。账户增删后调用。
func (a *app) refreshTray() {
	if a.tray == nil {
		return
	}
	items, rows := buildTrayItems(a.store.Accounts(), a.showMain)
	a.trayRows = rows
	a.tray.SetMenu(mygo.NewMenu(items))
}

// buildTrayItems 生成托盘菜单模板：已录入的前三条各占一项——名称做标签、
// 当前验证码做徽标、点击复制；其后是打开主窗口与退出。rows 是前三条的
// 菜单项，供每秒刷新徽标。
func buildTrayItems(accounts []Account, showMain func()) (items, rows []*mygo.MenuItem) {
	n := min(trayCount, len(accounts))
	for _, acc := range accounts[:n] {
		acc := acc
		item := &mygo.MenuItem{
			ID:      "code-" + acc.Name,
			Label:   acc.Name,
			Badge:   badgeFor(acc, time.Now()),
			ToolTip: "点击复制验证码",
			Click: func(*mygo.MenuItem, *mygo.Window) {
				// 点击时现算，复制的永远是当时的码。
				if code, _, err := acc.TOTP(time.Now()); err == nil {
					mygo.Clipboard.WriteText(code)
				}
			},
		}
		items = append(items, item)
		rows = append(rows, item)
	}
	if n == 0 {
		items = append(items, &mygo.MenuItem{Label: "暂无账户，打开主窗口添加", Disabled: true})
	}
	items = append(items,
		mygo.Separator(),
		&mygo.MenuItem{Label: "打开主窗口", Click: func(*mygo.MenuItem, *mygo.Window) { showMain() }},
		&mygo.MenuItem{Label: "退出", Role: mygo.RoleQuit},
	)
	return items, rows
}

// badgeFor 是托盘菜单条目的徽标文本：当前验证码，三位一组。
func badgeFor(acc Account, now time.Time) string {
	code, _, err := acc.TOTP(now)
	if err != nil {
		return "— —"
	}
	return FormatCode(code)
}

// refreshTrayBadges 把托盘前三条的徽标刷成当前验证码。
func (a *app) refreshTrayBadges() {
	accounts := a.store.Accounts()
	for i, item := range a.trayRows {
		if i >= len(accounts) {
			break
		}
		item.SetBadge(badgeFor(accounts[i], time.Now()))
	}
}

// tickLoop 每秒在主线程刷新托盘徽标；窗口里的倒计时由 c.After 驱动。
func (a *app) tickLoop() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for range t.C {
		mygo.RunOnMain(func() { a.refreshTrayBadges() })
	}
}

func (a *app) showMain() {
	if a.win == nil || a.win.IsDestroyed() {
		return
	}
	a.win.Show()
	a.win.Focus()
}

// addDraft 校验并录入表单草稿，返回给 toast 的消息。
func (a *app) addDraft() (string, error) {
	secret := a.draftSecret
	name := a.draftName
	acc := Account{Name: name, Secret: secret}
	// 直接粘贴 otpauth:// URI 时解析出名称、算法等全部参数。
	if parsed, err := ParseOtpauthURI(secret); err == nil {
		acc = parsed
		if name != "" {
			acc.Name = name
		}
	}
	if acc.Name == "" {
		a.formErr = "请填写账户名称"
		return "", fmt.Errorf("请填写账户名称")
	}
	if err := a.store.Add(acc); err != nil {
		a.formErr = err.Error()
		return "", err
	}
	a.draftName = ""
	a.draftSecret = ""
	a.formErr = ""
	a.refreshTray()
	return "已添加 " + acc.Name, nil
}

func (a *app) removeAccount(name string) {
	for i, acc := range a.store.Accounts() {
		if acc.Name == name {
			a.store.Remove(i)
			break
		}
	}
	delete(qrCache, name)
	delete(a.qrZoom, name)
	a.refreshTray()
}

// view 从状态构建主窗口的界面，每帧由 MyGo 在主线程调用。
func (a *app) view(c *ui.Context) {
	t := c.Theme()
	now := time.Now()
	// 驱动倒计时：下一秒边界（略过边界一点，避免和代码翻转竞态）再来一帧。
	c.After(time.Until(now.Truncate(time.Second).Add(time.Second)) + 20*time.Millisecond)

	accounts := a.store.Accounts()

	ui.Column(c).Fill().Padding(18).Gap(12).Children(func() {
		ui.Text(c, "两步验证码").FontSize(22).Bold()

		// 录入表单：名称、密钥（或 otpauth:// URI）、添加。
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			nameInput := ui.TextInput(c.Key("draft-name"), &a.draftName).
				Label("名称").Placeholder("如 GitHub").Grow(1)
			secretInput := ui.TextInput(c.Key("draft-secret"), &a.draftSecret).
				Label("密钥").Placeholder("粘贴 MFA 密钥").Grow(1).Font("monospace")
			add := ui.PrimaryButton(c, "添加")
			if nameInput.Submitted() || secretInput.Submitted() || add.Clicked() {
				if msg, err := a.addDraft(); err == nil {
					c.Toast(msg)
				}
			}
		})
		if a.formErr != "" {
			ui.Text(c, a.formErr).FontSize(12).TextColor(t.Danger)
		}

		ui.Divider(c)

		if len(accounts) == 0 {
			ui.Column(c).Fill().Center().Grow(1).Children(func() {
				ui.Text(c, "还没有账户\n在上面粘贴密钥添加一个吧").
					TextAlign(ui.Center).TextColor(t.TextMuted)
			})
			return
		}

		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Fill().Gap(10).Children(func() {
				for _, acc := range accounts {
					acc := acc
					a.codeCard(c, t, acc, now)
				}
			})
		})
	})
}

// codeCard 渲染一个账户的验证码卡片：二维码独占左侧整列（点开大图供
// 手机扫码），右侧上方是名称、验证码与图标动作，下方是倒计时。
func (a *app) codeCard(c *ui.Context, t *ui.Theme, acc Account, now time.Time) {
	code, remaining, err := acc.TOTP(now)

	// 进度条平滑：整秒目标值交给动画匀速追赶（1 秒走完一格的距离），
	// 不再一格一格跳。时间窗重开时 target 反超当前值，直接跳回满格。
	smooth := float32(1)
	card := ui.Row(c.Key(acc.Name)).Fill().Padding(12).Gap(14).
		Radius(10).Background(t.Surface).AlignItems(ui.Center)
	if err == nil {
		target := float32(remaining) / float32(acc.period())
		smooth = card.AnimateWith("countdown-"+acc.Name, target, time.Second, ui.Linear)
		if target > smooth {
			smooth = target
		}
	}
	card.Children(func() {
		// 左：二维码，占满左侧整列。点开放大，手机上的 MFA 工具扫码即可导入。
		if qr := qrImage(acc); qr != nil {
			if a.qrZoom == nil {
				a.qrZoom = map[string]*bool{}
			}
			zoom, ok := a.qrZoom[acc.Name]
			if !ok {
				zoom = new(bool)
				a.qrZoom[acc.Name] = zoom
			}
			qrBtn := ui.Button(c, "").Label("二维码").
				Tooltip("点开大图，用手机 MFA 工具扫码").
				Background(t.Text).Radius(8).Padding(0).
				Children(func() {
					// 固定尺寸：接近卡片自然高度，又不与卡片高度互相依赖。
					ui.Image(c, qr).Width(66).Height(66)
				})
			ui.Popover(c, qrBtn, zoom, func() {
				ui.Column(c).Padding(18).Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Image(c, qr).Width(220).Height(220)
					ui.Text(c, "用手机上的 MFA 工具扫码导入").FontSize(13).TextColor(t.TextMuted)
				})
			})
		}

		// 右列：上方名称与码、动作；下方倒计时。
		ui.Column(c).Grow(1).Gap(10).Children(func() {
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, acc.Name).FontSize(13).TextColor(t.TextMuted)
					switch {
					case err != nil:
						ui.Text(c, "密钥无效").FontSize(22).Bold().TextColor(t.Danger).Tooltip(err.Error())
					default:
						ui.Text(c, FormatCode(code)).FontSize(28).Bold().Font("monospace")
					}
				})

				// 图标动作。Toolbar 里的按钮平时无边框，悬停才显底色。
				ui.Toolbar(c, func() {
					if err == nil {
						if ui.Button(c, "").Label("复制").Tooltip("复制验证码").
							Children(func() { ui.Icon(c, iconCopy) }).Clicked() {
							// 走视图的剪贴板服务，真实窗口写系统剪贴板。
							c.WriteClipboard(code)
							c.Toast("已复制 " + acc.Name + " " + FormatCode(code))
						}
					}
					// OnClick 延迟到本帧构建结束后再删，遍历安全。
					ui.Button(c, "").Label("删除").Tooltip("删除账户").
						Children(func() { ui.Icon(c, iconTrash) }).
						OnClick(func() { a.removeAccount(acc.Name) })
				}).Label(acc.Name + " 的操作")
			})

			if err == nil {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					// 倒计时从右往左收：剩得越多右侧越长，随时间向右收敛。
					ui.Progress(c, float64(smooth)).Reverse().Grow(1)
					ui.Textf(c, "%3ds", remaining).TextColor(t.TextMuted).MinWidth(38).TextAlign(ui.End)
				})
			}
		})
	})
}
