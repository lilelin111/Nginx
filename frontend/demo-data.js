// 文件作用：内置演示报告，让前端在没有后端 API 时也能直接打开并完整预览。
// 数据结构严格对应 internal/report.Result 的 JSON 输出。
// 真实使用时可通过页面右上角“导入 JSON”替换为后端命令行输出。
window.DEMO_ANALYSIS = {
  metadata: {
    source_format: "nginx-combined",
    generated_at: "2026-12-01T20:52:31+08:00",
    time_zone: "Asia/Shanghai",
    time_bucket: "1h0m0s",
    range_start: "2026-11-30T06:00:00+08:00",
    range_end: "2026-12-01T05:59:59+08:00",
    total_lines: 142860,
    parsed_lines: 141932,
    included_lines: 141932,
    filtered_lines: 0,
    invalid_lines: 928,
    error_samples: [
      { line: 1842, message: "第 1842 行，字段 remote_addr 解析失败: ParseAddr(\"unknown\"): unable to parse IP" },
      { line: 3907, message: "第 3907 行，字段 time_local 解析失败: cannot parse \"03/Dec/2026:24:10:01 +0800\" as \"02/Jan/2006:15:04:05 -0700\"" },
      { line: 6514, message: "第 6514 行，字段 request 解析失败: 请求行格式错误: \"-\"" },
      { line: 9880, message: "第 9880 行，字段 status_code 解析失败: 无效的 HTTP 状态码 \"999\"" },
      { line: 12043, message: "第 12043 行，字段 body_bytes_sent 解析失败: 响应大小不是整数" }
    ],
    warning: ""
  },
  summary: {
    total_visits: 141932,
    unique_ips: 7428,
    unique_paths: 1163,
    invalid_rate: 0.65,
    busiest_ip: { ip: "203.0.113.48", count: 13842, percentage: 9.75 },
    busiest_status: { status_code: 200, count: 112846, percentage: 79.51 },
    busiest_path: { path: "/api/v1/catalog", count: 38420, percentage: 27.07 },
    busiest_period: { start: "2026-11-30T10:00:00+08:00", count: 9210 }
  },
  top_ips: [
    { ip: "203.0.113.48", count: 13842, percentage: 9.75 },
    { ip: "198.51.100.17", count: 9416, percentage: 6.63 },
    { ip: "192.0.2.84", count: 7308, percentage: 5.15 },
    { ip: "203.0.113.112", count: 5941, percentage: 4.19 },
    { ip: "198.51.100.203", count: 4872, percentage: 3.43 },
    { ip: "192.0.2.19", count: 3650, percentage: 2.57 },
    { ip: "203.0.113.7", count: 2984, percentage: 2.10 },
    { ip: "198.51.100.91", count: 2410, percentage: 1.70 }
  ],
  status_codes: [
    { status_code: 200, count: 112846, percentage: 79.51 },
    { status_code: 201, count: 6842, percentage: 4.82 },
    { status_code: 204, count: 5732, percentage: 4.04 },
    { status_code: 302, count: 5420, percentage: 3.82 },
    { status_code: 304, count: 1000, percentage: 0.70 },
    { status_code: 400, count: 2140, percentage: 1.51 },
    { status_code: 404, count: 6572, percentage: 4.63 },
    { status_code: 500, count: 902, percentage: 0.64 },
    { status_code: 502, count: 478, percentage: 0.34 }
  ],
  status_classes: [
    { category: "2xx", count: 125420, percentage: 88.37 },
    { category: "3xx", count: 6420, percentage: 4.52 },
    { category: "4xx", count: 8712, percentage: 6.14 },
    { category: "5xx", count: 1380, percentage: 0.97 }
  ],
  top_paths: [
    { path: "/api/v1/catalog", count: 38420, percentage: 27.07 },
    { path: "/api/v1/search", count: 27560, percentage: 19.42 },
    { path: "/", count: 18950, percentage: 13.35 },
    { path: "/login", count: 12740, percentage: 8.98 },
    { path: "/assets/app.9d2f.css", count: 8320, percentage: 5.86 },
    { path: "/api/v1/cart", count: 6540, percentage: 4.61 },
    { path: "/health", count: 3210, percentage: 2.26 }
  ],
  time_buckets: [
    { start: "2026-11-30T06:00:00+08:00", count: 3210 },
    { start: "2026-11-30T07:00:00+08:00", count: 4410 },
    { start: "2026-11-30T08:00:00+08:00", count: 7120 },
    { start: "2026-11-30T09:00:00+08:00", count: 8540 },
    { start: "2026-11-30T10:00:00+08:00", count: 9210 },
    { start: "2026-11-30T11:00:00+08:00", count: 7920 },
    { start: "2026-11-30T12:00:00+08:00", count: 6350 },
    { start: "2026-11-30T13:00:00+08:00", count: 6880 },
    { start: "2026-11-30T14:00:00+08:00", count: 7450 },
    { start: "2026-11-30T15:00:00+08:00", count: 9126 },
    { start: "2026-11-30T16:00:00+08:00", count: 7790 },
    { start: "2026-11-30T17:00:00+08:00", count: 8310 },
    { start: "2026-11-30T18:00:00+08:00", count: 6940 },
    { start: "2026-11-30T19:00:00+08:00", count: 6520 },
    { start: "2026-11-30T20:00:00+08:00", count: 8080 },
    { start: "2026-11-30T21:00:00+08:00", count: 7460 },
    { start: "2026-11-30T22:00:00+08:00", count: 6710 },
    { start: "2026-11-30T23:00:00+08:00", count: 5890 },
    { start: "2026-12-01T00:00:00+08:00", count: 4210 },
    { start: "2026-12-01T01:00:00+08:00", count: 2880 },
    { start: "2026-12-01T02:00:00+08:00", count: 1970 },
    { start: "2026-12-01T03:00:00+08:00", count: 1480 },
    { start: "2026-12-01T04:00:00+08:00", count: 1320 },
    { start: "2026-12-01T05:00:00+08:00", count: 2156 }
  ]
};
