# LogScope 前端

这是与 Go 后端解耦的静态日志分析仪表盘。后端代码没有被修改。

## 数据流

1. 后端命令行将分析结果 JSON 写到标准输出。
2. 前端读取该 JSON。
3. 前端完成排序、百分比兼容、时间趋势、状态码分布和错误样本展示。

后端没有 HTTP API，因此前端不伪造接口。使用真实数据时，在页面右上角选择“导入 JSON”；也可以直接导入 `sample-analysis.json` 检查导入流程。

## 打开方式

直接双击 `index.html` 即可。也可以从项目根目录启动零依赖静态服务器：

```powershell
node .\frontend\server.js
```

然后访问 `http://127.0.0.1:4173`。

## 生成后端 JSON

在项目根目录运行后端，并把标准输出重定向为 JSON 文件。下面的日志路径需要替换为真实文件：

```powershell
go run ./cmd/loganalyzer -file .\testdata\access.log -tz Asia/Shanghai -bucket 1h -top 10 > .\frontend\analysis.json
```

如果命令本身报错，JSON 文件不会生成完整报告，应先处理后端命令行的运行问题。前端不会修改后端源码。

## 文件职责

- `index.html`：页面结构和语义化布局。
- `styles.css`：响应式视觉样式和图表样式。
- `app.js`：JSON 导入、字段兼容、排序和渲染。
- `demo-data.js`：无需后端即可查看的演示报告。
- `sample-analysis.json`：可直接导入的示例后端报告。
- `server.js`：零依赖本地静态服务器。
