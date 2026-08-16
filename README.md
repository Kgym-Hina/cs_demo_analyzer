# CS2 Demo AI Analyzer

一个使用 Go 编写的 CS2 Mirage Demo CLI 分析器。它把单场 `.dem` 解析为按回合、约 10 秒时间窗口聚合的 JSON 和 LLM 友好的文本摘要。

## 使用

```bash
go run ./cmd/cs-analyzer match.dem
```

也可以先构建：

```bash
go build -o bin/cs-analyzer ./cmd/cs-analyzer
bin/cs-analyzer match.dem
```

输入 `match.dem` 后，会在同一目录生成：

```text
match.json
match.txt
```

当前只接受 CS2 的 `de_mirage` Demo。输出包含回合编号、双方开始经济、玩家装备、区域位置和移动、击杀、伤害、关键道具、炸弹事件、死亡时间以及回合结果。

如果 Demo 在文件末尾缺少完整结束帧，但前面的数据仍可解析，工具会继续输出已解析内容，并在 JSON 与文本顶部加入警告；格式错误或不支持的地图仍会直接报错。

## 跨平台构建

macOS Apple Silicon：

```bash
GOOS=darwin GOARCH=arm64 go build -o bin/cs-analyzer-darwin-arm64 ./cmd/cs-analyzer
```

Windows 64 位：

```bash
GOOS=windows GOARCH=amd64 go build -o bin/cs-analyzer-windows-amd64.exe ./cmd/cs-analyzer
```

## 目录结构

```text
cmd/cs-analyzer/       CLI 入口
internal/app/          命令编排与输出文件命名
internal/parser/       CS2 Demo 解析与事件归一化
internal/mapper/mirage Mirage 坐标到语义区域的映射
internal/model/        JSON 与文本导出的领域模型
internal/export/json/  JSON 导出
internal/export/text/  LLM 文本导出
```

解析底层使用 `demoinfocs-golang` 的 CS2 支持，区域映射和导出逻辑保持在项目内部，便于后续扩展地图或输出格式。
