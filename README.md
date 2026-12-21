# opt.2fa — 菜单栏两步验证码工具

macOS 菜单栏上的 TOTP 两步验证（2FA）验证码生成器，用 [MyGo](https://github.com/egoist/mygo)（Go 原生 UI）构建，不依赖 WebView。

![截图](docs/screenshot.png)

## 功能

- **主窗口**：录入账户只需名称 + MFA 密钥；直接粘贴服务商给的 `otpauth://totp/...` 链接也能自动识别全部参数
- **二维码**：每张卡片左侧是密钥二维码，点击放大，用手机上的 MFA 工具扫码即可把账户迁移过去
- **验证码卡片**：等宽大字显示（三位一组）、无边框图标按钮复制/删除、倒计时进度条贴右侧平滑收敛（不跳格）
- **托盘**：菜单栏图标常驻，点开即见**前三条**验证码，点击即复制当前码（复制时现算，永远是新鲜的）；窗口关闭缩回托盘，不占 Dock
- **算法**：RFC 6238，SHA1/SHA256/SHA512、6/8 位、自定义周期，全部可配置
- **存储**：`~/Library/Application Support/otp2fa/accounts.json`，权限 0600

## 下载

从 [Releases](https://github.com/bambuo/opt.2fa/releases) 下载 `otp2fa-x.y.z-arm64.dmg`，拖进 Applications 即可（Apple Silicon）。

## 从源码构建

需要 Go 1.27+。

```sh
go tool mygo build -platform darwin/arm64   # 产出 build/darwin-arm64/otp2fa.app 与 dmg
# 其它平台
go tool mygo build -platform darwin/universal,windows/amd64,linux/amd64
```

开发调试：

```sh
go tool mygo dev          # live reload
go test ./...             # 全部测试（含 RFC 6238 官方向量）
go tool mygo vet .        # 检查原生 UI 构建值的误用
```

端到端驱动真实应用：

```sh
go build -tags e2e -o /tmp/otp2fa-e2e .
MYGO_AUTOMATION=/tmp/otp2fa.sock /tmp/otp2fa-e2e
mygo-automation open --socket /tmp/otp2fa.sock   # 需 go install .../cmd/mygo-automation
```

## 使用

1. 启动后窗口自动打开；粘贴服务商给出的 MFA 密钥（或二维码内容 `otpauth://` 链接），起个名字，点「添加」
2. 需要验证码时点菜单栏盾牌图标，点任意一条即复制
3. 点卡片上的二维码放大后，手机 MFA 工具扫码可导入同一账户
4. 退出走托盘菜单的「退出」（⌘Q）

## 项目结构

```
main.go     应用入口、主窗口视图与托盘
totp.go     TOTP 算法（RFC 6238）与账户模型
otpauth.go  otpauth:// URI 解析
qrcode.go   二维码生成与缓存
store.go    账户 JSON 存储
icons.go    卡片动作的 SVG 图标
cmd/genicon 生成托盘图标 PNG
```
