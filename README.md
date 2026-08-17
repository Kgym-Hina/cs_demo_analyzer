# CS2 Demo AI Analyzer

一个使用 Go 编写的 CS2 Demo CLI 与浏览器 UI 分析器。它把单场 `.dem` 解析为按回合、可调时间窗口聚合的 JSON 和 LLM 友好的文本摘要。

## 使用

```bash
go run ./cmd/cs-analyzer match.dem
```

也可以先构建：

```bash
go build -o bin/cs-analyzer ./cmd/cs-analyzer
bin/cs-analyzer match.dem
```

启动本地浏览器 UI：

```bash
cs-analyzer ui
```

UI 支持拖拽导入 Demo、调整时间窗口（5–30 秒）和位置采样间隔（1–5 秒），并直接预览或下载 JSON/TXT 结果。默认需要在页面输入访问密码；本地模式默认监听随机端口并自动打开浏览器。

启动远端服务：

```bash
cs-analyzer serve --listen 0.0.0.0:18081
```

页面认证默认开启，内置默认密码为 `6657UPUP`。生产环境建议通过环境变量或参数修改：

```bash
CS_ANALYZER_PASSWORD='your-password' cs-analyzer serve --listen 0.0.0.0:18081
cs-analyzer serve --listen 0.0.0.0:18081 --password 'your-password'
```

如需关闭页面认证：

```bash
cs-analyzer serve --listen 0.0.0.0:18081 --no-auth
```

应用认证由页面和应用 API 处理，不依赖 Nginx Basic Auth。登录会话保存在内存中，服务重启后需要重新登录。

输入 `match.dem` 后，会在同一目录生成：

```text
match.json
match.txt
```

当前支持 CS2 的 `de_mirage`、`de_nuke`、`de_inferno`、`de_ancient` 和 `de_train` Demo。输出包含回合编号、双方开始经济、玩家装备、区域位置和移动、击杀、伤害、关键道具、炸弹事件、死亡时间以及回合结果。Nuke 与 Train 会区分不同高度的区域；其他地图优先使用 Demo 自带的语义区域名，并用坐标区域映射补齐事件。

如果 Demo 在文件末尾缺少完整结束帧，但前面的数据仍可解析，工具会继续输出已解析内容，并在 JSON 与文本顶部加入警告；格式错误或不支持的地图仍会直接报错。

## 远端部署

Release 会提供 Linux x64 可执行文件。服务器可使用 `deploy/cs-analyzer.service` 作为 systemd 服务模板，并将 `CS_ANALYZER_PASSWORD` 写入 `/etc/cs-analyzer.env`。反向代理只需要把域名转发到服务端口 `18081`，不需要配置 Basic Auth。

## 跨平台构建

macOS Apple Silicon：

```bash
GOOS=darwin GOARCH=arm64 go build -o bin/cs-analyzer-darwin-arm64 ./cmd/cs-analyzer
```

Windows 64 位：

```bash
GOOS=windows GOARCH=amd64 go build -o bin/cs-analyzer-windows-amd64.exe ./cmd/cs-analyzer
```

Linux 64 位：

```bash
GOOS=linux GOARCH=amd64 go build -o bin/cs-analyzer-linux-amd64 ./cmd/cs-analyzer
```

## GitHub Release

推送 `v*` tag 后，GitHub Actions 会自动创建 Release，并上传：

```text
cs-analyzer-darwin-arm64
cs-analyzer-windows-amd64.exe
cs-analyzer-linux-amd64
SHA256SUMS
```

例如：

```bash
git tag v0.3.0
git push origin v0.3.0
```

## 目录结构

```text
cmd/cs-analyzer/       CLI 入口
internal/app/          命令编排与输出文件命名
internal/parser/       CS2 Demo 解析与事件归一化
internal/mapper/          地图注册与区域映射
internal/mapper/mirage    Mirage 坐标到语义区域的映射
internal/mapper/nuke      Nuke 坐标与上下层到语义区域的映射
internal/mapper/inferno   Inferno 区域映射
internal/mapper/ancient   Ancient 区域映射
internal/mapper/train     Train 坐标与上下层区域映射
internal/model/        JSON 与文本导出的领域模型
internal/export/json/  JSON 导出
internal/export/text/  LLM 文本导出
internal/ui/            本地/远端 UI、页面认证与静态资源
deploy/                 systemd 服务模板
```

解析底层使用 `demoinfocs-golang` 的 CS2 支持，区域映射和导出逻辑保持在项目内部，便于后续扩展地图或输出格式。
