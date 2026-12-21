# AGENTS.md — 给编码代理的项目指南

macOS 菜单栏 TOTP 验证码工具，Go + [MyGo](https://github.com/egoist/mygo) 原生 UI（无 WebView）。

## 事实源

不要凭记忆写 MyGo API。先定位锁定的源码与文档：

```sh
go list -m -f '{{.Dir}}' github.com/egoist/mygo   # 记为 <MYGO>
```

API 以 `<MYGO>/ui/doc.go`、实现注释与 `<MYGO>/docs/` 为准（托盘/菜单在 `docs/menus.md`，
剪贴板等平台能力在 `docs/native.md`，原生 UI 组件在 `docs/ui/`）。

## 常用命令

```sh
go test ./...            # 全部测试，必须全过
go tool mygo vet .       # 原生 UI 构建值误用检查，改 UI 后必跑
go tool mygo build -platform darwin/arm64     # 产出 .app 与 dmg 到 build/
go build -tags e2e -o /tmp/otp2fa-e2e .       # 端到端构建（automation 插件）
go run ./cmd/genicon     # 重新生成 resources/tray.png（托盘图标源码在 cmd/genicon/main.go）
```

端到端驱动：`MYGO_AUTOMATION=/tmp/otp2fa.sock /tmp/otp2fa-e2e` 启动后用
`mygo-automation open --socket /tmp/otp2fa.sock`、`snapshot -i`、`press @eN`、
`fill key=...`、`screenshot file.png`。改 UI 尽量用 `ui.NewTester` 视图测试验证，
再上真机截图确认。

## 关键约定与已踩过的坑

### 视图契约（main.go 的 view/codeCard）

- `ui.Element` 只在本次构建有效，**绝不存进 app 状态或包变量**；跨帧持标识用
  `ui.Handle`，跨帧回调经 app 字段。`mygo vet` 会抓。
- 视图每帧重跑：不建路由、缓存、连接。定时刷新用 `c.After(下一秒)`（主窗口
  验证码每秒重绘就是这么驱动的），别起 UI goroutine。
- 修改正在遍历的集合（删除卡片）必须 `OnClick`（延迟到构建后），不能 `Clicked()` 内联。
- 图标按钮模板：`ui.Button(c, "").Label("复制").Tooltip("...").Children(func(){ ui.Icon(c, iconCopy) }).Clicked()`
  —— icon-only 按钮必须给 Label（无障碍名），Tester 测试也靠它定位。

### 剪贴板（重要）

- 视图内复制用 `c.WriteClipboard(code)`（`ui.Context` 方法）。
- 托盘菜单 Click 里用 `mygo.Clipboard.WriteText(code)`。
- **`mygo.Clipboard.WriteText` 在 `ui.Tester`/headless 环境会死锁**——视图代码
  千万别改成调 mygo.Clipboard，否则 go test 直接挂死（曾因此浪费一轮调试）。

### 平滑倒计时（codeCard）

进度条值 = `remaining/period`，每秒才变一次，直接给 `ui.Progress` 会一格一格跳。
现状：`card.AnimateWith("countdown-"+名字, target, time.Second, ui.Linear)` 让动画
匀速追赶；`target > smooth`（时间窗重开）时直接跳回满格。动画 key 挂在卡片元素上。
注意：每秒变化的动画会让 automation 的 `--settle` 永远超时（10s 警告可忽略），
批量录入测试别依赖 settle，直接写 `accounts.json` 再重启。

### 托盘（refreshTray / buildTrayItems）

- `buildTrayItems(accounts, showMain)` 是纯函数，返回菜单模板与前三条的
  `*mygo.MenuItem`，便于单测（tray_test.go）。`*mygo.MenuItem` 是持久 Go 对象，
  可以跨帧存在 app 里（`trayRows`），每秒在主线程 `SetBadge` 刷新徽标。
- 跨 goroutine 改状态用 `mygo.RunOnMain`（tickLoop）。托盘菜单的 badge 与
  Label 是平台菜单，改了下次打开生效。
- 关窗缩托盘：`OnClose` + `e.PreventDefault()` + `win.Hide()`；`quitting`
  标志在 `OnBeforeQuit` 里置位。Dock 图标隐藏用
  `mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)`。
- 托盘菜单退出项要显式 `Label: "退出"`（RoleQuit 默认标签是英文 "Quit xxx"）。

### TOTP（totp.go）

- RFC 6238 向量（totp_test.go）：HMAC 密钥长度必须等于哈希输出长度
  （SHA1=20B、SHA256=32B、SHA512=64B）；RFC 印刷版 SHA256 向量有 3 处勘误，
  测试里已按修正值断言并注明，**别改回去**。
- 界面文案不出现 Base32/otpauth 等技术词（用户只认识「MFA 密钥」），
  `otpauth://` 自动识别是内部行为。

### 窗口与尺寸

- 默认 `Width: 380` 且 `MinWidth: 380`（默认宽即最小宽），`Height: 540`、
  `MinHeight: 400`，`StateKey: "main"` 记忆位置。
- 改默认尺寸时注意 StateKey 会恢复旧尺寸，真机验证前删数据目录
  （`~/Library/Application Support/otp2fa/`；e2e 版目录带 `-e2e` 后缀）。

### 存储（store.go）

- 账户文件 `PathUserData/accounts.json`，权限 0600（里面是密钥）。
- `Store.Add/Remove` 落盘失败要回滚内存（已有实现，别破坏）。
- `LoadStore` 对单个坏密钥不报错，显示层标「密钥无效」。

### 发布

1. 改 `mygo.json` 的 `version`
2. `go test ./... && go tool mygo vet .` 全绿
3. `go tool mygo build -platform darwin/arm64`
4. `git tag vX.Y.Z && git push origin vX.Y.Z`
5. `gh release create vX.Y.Z build/darwin-arm64/*.dmg --title ... --notes ...`
