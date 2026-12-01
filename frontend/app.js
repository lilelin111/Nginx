// 文件作用：加载后端 JSON、兼容当前字段偏差，并渲染分析仪表盘。
// 项目中的位置：frontend/app.js。
// 约束：前端只读取 JSON，不启动、不调用、也不修改 Go 后端。
(() => {
  "use strict";

  const MAX_FILE_BYTES = 25 * 1024 * 1024;
  const STATUS_ORDER = ["1xx", "2xx", "3xx", "4xx", "5xx"];
  const STATUS_COLORS = {
    "1xx": "#7b8780",
    "2xx": "#147a59",
    "3xx": "#326f9c",
    "4xx": "#af6c17",
    "5xx": "#b3433f"
  };

  const elements = {
    sourceChip: document.getElementById("source-chip"),
    sourceName: document.getElementById("source-name"),
    demoButton: document.getElementById("demo-button"),
    rawButton: document.getElementById("raw-button"),
    importButton: document.getElementById("import-button"),
    fileInput: document.getElementById("file-input"),
    overviewMeta: document.getElementById("overview-meta"),
    overviewTotal: document.getElementById("overview-total"),
    overviewRange: document.getElementById("overview-range"),
    warningBanner: document.getElementById("warning-banner"),
    warningText: document.getElementById("warning-text"),
    metricVisits: document.getElementById("metric-visits"),
    metricVisitsNote: document.getElementById("metric-visits-note"),
    metricIps: document.getElementById("metric-ips"),
    metricIpsNote: document.getElementById("metric-ips-note"),
    metricPaths: document.getElementById("metric-paths"),
    metricPathsNote: document.getElementById("metric-paths-note"),
    metricInvalid: document.getElementById("metric-invalid"),
    metricInvalidNote: document.getElementById("metric-invalid-note"),
    invalidCard: document.querySelector(".metric-card-alert"),
    timelineChart: document.getElementById("timeline-chart"),
    timelineCaption: document.getElementById("timeline-caption"),
    peakPeriod: document.getElementById("peak-period"),
    statusDonut: document.getElementById("status-donut"),
    statusTotal: document.getElementById("status-total"),
    statusLegend: document.getElementById("status-legend"),
    ipTableBody: document.getElementById("ip-table-body"),
    pathTableBody: document.getElementById("path-table-body"),
    qualityBadge: document.getElementById("quality-badge"),
    qualityTotal: document.getElementById("quality-total"),
    qualityParsed: document.getElementById("quality-parsed"),
    qualityFiltered: document.getElementById("quality-filtered"),
    qualityInvalid: document.getElementById("quality-invalid"),
    qualityProgressFill: document.getElementById("quality-progress-fill"),
    errorTableBody: document.getElementById("error-table-body"),
    footerGenerated: document.getElementById("footer-generated"),
    dropOverlay: document.getElementById("drop-overlay"),
    toast: document.getElementById("toast"),
    rawDialog: document.getElementById("raw-dialog"),
    rawJson: document.getElementById("raw-json"),
    closeRawButton: document.getElementById("close-raw-button")
  };

  const state = {
    report: null,
    sourceName: "示例报告",
    isFile: false,
    raw: null
  };

  let toastTimer = null;
  let dragDepth = 0;

  init();

  function init() {
    bindEvents();
    if (window.DEMO_ANALYSIS) {
      loadReport(window.DEMO_ANALYSIS, "示例报告", false);
    } else {
      showToast("未找到内置演示数据，请导入后端 JSON 报告", true);
    }
  }

  function bindEvents() {
    elements.importButton.addEventListener("click", () => elements.fileInput.click());
    elements.demoButton.addEventListener("click", () => {
      if (!window.DEMO_ANALYSIS) {
        showToast("内置演示数据不可用", true);
        return;
      }
      loadReport(window.DEMO_ANALYSIS, "示例报告", false);
      showToast("已恢复演示报告");
    });

    elements.fileInput.addEventListener("change", () => {
      const file = elements.fileInput.files && elements.fileInput.files[0];
      if (file) {
        importFile(file);
      }
      elements.fileInput.value = "";
    });

    elements.rawButton.addEventListener("click", () => {
      if (!state.raw) {
        return;
      }
      elements.rawJson.textContent = JSON.stringify(state.raw, null, 2);
      elements.rawDialog.showModal();
    });

    elements.closeRawButton.addEventListener("click", () => elements.rawDialog.close());
    elements.rawDialog.addEventListener("click", (event) => {
      if (event.target === elements.rawDialog) {
        elements.rawDialog.close();
      }
    });

    document.addEventListener("dragenter", handleDragEnter);
    document.addEventListener("dragover", handleDragOver);
    document.addEventListener("dragleave", handleDragLeave);
    document.addEventListener("drop", handleDrop);
  }

  function handleDragEnter(event) {
    if (!hasFileDrag(event)) {
      return;
    }
    event.preventDefault();
    dragDepth += 1;
    elements.dropOverlay.classList.add("is-visible");
    elements.dropOverlay.setAttribute("aria-hidden", "false");
  }

  function handleDragOver(event) {
    if (!hasFileDrag(event)) {
      return;
    }
    event.preventDefault();
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = "copy";
    }
  }

  function handleDragLeave(event) {
    if (!hasFileDrag(event)) {
      return;
    }
    event.preventDefault();
    dragDepth = Math.max(0, dragDepth - 1);
    if (dragDepth === 0) {
      hideDropOverlay();
    }
  }

  function handleDrop(event) {
    if (!hasFileDrag(event)) {
      return;
    }
    event.preventDefault();
    dragDepth = 0;
    hideDropOverlay();

    const file = event.dataTransfer && event.dataTransfer.files && event.dataTransfer.files[0];
    if (file) {
      importFile(file);
    }
  }

  function hasFileDrag(event) {
    return Boolean(event.dataTransfer && Array.from(event.dataTransfer.types || []).includes("Files"));
  }

  function hideDropOverlay() {
    elements.dropOverlay.classList.remove("is-visible");
    elements.dropOverlay.setAttribute("aria-hidden", "true");
  }

  async function importFile(file) {
    if (file.size > MAX_FILE_BYTES) {
      showToast("JSON 文件不能超过 25 MB", true);
      return;
    }

    try {
      const text = await file.text();
      const parsed = JSON.parse(text);
      loadReport(parsed, file.name, true);
      showToast(`已载入 ${file.name}`);
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      showToast(`载入失败：${message}`, true);
    }
  }

  function loadReport(raw, sourceName, isFile) {
    const report = normalizeReport(raw);
    state.report = report;
    state.sourceName = sourceName;
    state.isFile = isFile;
    state.raw = raw;
    renderReport(report);
  }

  function normalizeReport(raw) {
    if (!isObject(raw)) {
      throw new Error("报告根节点必须是 JSON 对象");
    }
    if (!isObject(raw.metadata) && !isObject(raw.summary) && !Array.isArray(raw.top_ips)) {
      throw new Error("JSON 中未找到 metadata、summary 或 top_ips 字段");
    }

    const metadata = isObject(raw.metadata) ? raw.metadata : {};
    const summary = isObject(raw.summary) ? raw.summary : {};
    const statusCodes = asArray(raw.status_codes)
      .map(normalizeStatus)
      .filter(Boolean)
      .sort((a, b) => b.count - a.count || a.status_code - b.status_code);

    let statusClasses = asArray(raw.status_classes)
      .map(normalizeCategory)
      .filter(Boolean);

    if (statusClasses.length === 0 && statusCodes.length > 0) {
      const derived = new Map();
      for (const item of statusCodes) {
        const category = `${Math.floor(item.status_code / 100)}xx`;
        derived.set(category, (derived.get(category) || 0) + item.count);
      }
      statusClasses = Array.from(derived, ([category, count]) => ({ category, count, percentage: 0 }));
    }
    statusClasses.sort((a, b) => statusCategoryIndex(a.category) - statusCategoryIndex(b.category));

    const classTotal = statusClasses.reduce((sum, item) => sum + item.count, 0);
    const includedLines = toFiniteNumber(metadata.included_lines, 0);
    const summaryVisits = toFiniteNumber(summary.total_visits, 0);
    const totalVisits = includedLines || classTotal || summaryVisits;

    const topIPs = asArray(raw.top_ips)
      .map((item) => normalizeIp(item, totalVisits))
      .filter(Boolean)
      .sort((a, b) => b.count - a.count || a.ip.localeCompare(b.ip));

    const topPaths = asArray(raw.top_paths)
      .map((item) => normalizePath(item, totalVisits))
      .filter(Boolean)
      .sort((a, b) => b.count - a.count || a.path.localeCompare(b.path));

    const timeBuckets = asArray(raw.time_buckets)
      .map(normalizeBucket)
      .filter(Boolean)
      .sort((a, b) => a.date.getTime() - b.date.getTime());

    const invalidLines = toFiniteNumber(metadata.invalid_lines, 0);
    const totalLines = toFiniteNumber(metadata.total_lines, includedLines + invalidLines);
    const summaryInvalidRate = summary.invalid_rate;
    const invalidRate = Number.isFinite(Number(summaryInvalidRate))
      ? clamp(Number(summaryInvalidRate), 0, 100)
      : percentage(invalidLines, totalLines);

    const busiestIP = topIPs[0] || normalizeIp(summary.busiest_ip, totalVisits);
    const busiestPath = topPaths[0] || normalizePath(summary.busiest_path, totalVisits);
    const busiestStatus = statusCodes[0] || normalizeStatus(summary.busiest_status);
    const busiestPeriod = pickPeakBucket(timeBuckets) || normalizeBucket(summary.busiest_period);

    return {
      metadata: {
        sourceFormat: text(metadata.source_format, "nginx-combined"),
        generatedAt: text(metadata.generated_at, ""),
        timeZone: text(metadata.time_zone, "Local"),
        timeBucket: text(metadata.time_bucket, "1h0m0s"),
        rangeStart: text(metadata.range_start, ""),
        rangeEnd: text(metadata.range_end, ""),
        totalLines,
        parsedLines: toFiniteNumber(metadata.parsed_lines, includedLines),
        includedLines: totalVisits,
        filteredLines: toFiniteNumber(metadata.filtered_lines, 0),
        invalidLines,
        warning: text(metadata.warning, ""),
        errorSamples: asArray(metadata.error_samples)
          .map((item) => ({
            line: toFiniteNumber(item && item.line, 0),
            message: text(item && item.message, "未知解析错误")
          }))
          .slice(0, 20)
      },
      summary: {
        totalVisits,
        uniqueIPs: toFiniteNumber(summary.unique_ips, topIPs.length),
        uniquePaths: toFiniteNumber(summary.unique_paths, topPaths.length),
        invalidRate,
        busiestIP,
        busiestPath,
        busiestStatus,
        busiestPeriod
      },
      topIPs,
      statusCodes,
      statusClasses: statusClasses.map((item) => ({
        ...item,
        percentage: item.percentage || percentage(item.count, totalVisits || classTotal)
      })),
      topPaths,
      timeBuckets
    };
  }

  function normalizeIp(item, total) {
    if (!isObject(item)) {
      return null;
    }
    const ip = text(item.ip, "");
    const count = toFiniteNumber(item.count, 0);
    if (!ip) {
      return null;
    }
    return {
      ip,
      count,
      percentage: Number.isFinite(Number(item.percentage))
        ? clamp(Number(item.percentage), 0, 100)
        : percentage(count, total)
    };
  }

  function normalizePath(item, total) {
    if (!isObject(item)) {
      return null;
    }
    const requestPath = text(item.path, "");
    const count = toFiniteNumber(item.count, 0);
    if (!requestPath) {
      return null;
    }
    return {
      path: requestPath,
      count,
      percentage: Number.isFinite(Number(item.percentage))
        ? clamp(Number(item.percentage), 0, 100)
        : percentage(count, total)
    };
  }

  function normalizeStatus(item) {
    if (!isObject(item)) {
      return null;
    }
    const statusCode = toFiniteNumber(item.status_code, 0);
    if (statusCode < 100 || statusCode > 599) {
      return null;
    }
    return {
      status_code: statusCode,
      count: toFiniteNumber(item.count, 0),
      percentage: toFiniteNumber(item.percentage, 0)
    };
  }

  function normalizeCategory(item) {
    if (!isObject(item)) {
      return null;
    }
    const category = text(item.category, "");
    if (!/^[1-5]xx$/.test(category)) {
      return null;
    }
    return {
      category,
      count: toFiniteNumber(item.count, 0),
      percentage: toFiniteNumber(item.percentage, 0)
    };
  }

  function normalizeBucket(item) {
    if (!isObject(item)) {
      return null;
    }
    const start = text(item.start, "");
    const date = new Date(start);
    if (!start || Number.isNaN(date.getTime())) {
      return null;
    }
    return {
      start,
      date,
      count: toFiniteNumber(item.count, 0)
    };
  }

  function renderReport(report) {
    const { metadata, summary } = report;
    const formatter = createDateFormatter(metadata.timeZone);

    elements.sourceName.textContent = state.sourceName;
    elements.sourceChip.classList.toggle("is-file", state.isFile);

    const formatName = metadata.sourceFormat === "nginx-combined"
      ? "Nginx combined"
      : metadata.sourceFormat;
    elements.overviewMeta.textContent = [
      formatName,
      metadata.timeZone,
      formatDuration(metadata.timeBucket)
    ].join(" · ");
    elements.overviewTotal.textContent = formatNumber(summary.totalVisits);
    elements.overviewRange.textContent = formatRange(metadata.rangeStart, metadata.rangeEnd, formatter);

    const warning = resolveWarning(metadata);
    elements.warningBanner.hidden = !warning;
    elements.warningText.textContent = warning;

    elements.metricVisits.textContent = formatNumber(summary.totalVisits);
    elements.metricVisitsNote.textContent = metadata.filteredLines
      ? `已过滤 ${formatNumber(metadata.filteredLines)} 条时间范围外记录`
      : formatRange(metadata.rangeStart, metadata.rangeEnd, formatter);

    elements.metricIps.textContent = formatNumber(summary.uniqueIPs);
    elements.metricIpsNote.textContent = summary.busiestIP
      ? `最高来源 ${summary.busiestIP.ip}`
      : "来源地址去重";

    elements.metricPaths.textContent = formatNumber(summary.uniquePaths);
    elements.metricPathsNote.textContent = summary.busiestPath
      ? `最热路径 ${summary.busiestPath.path}`
      : "请求路径去重";

    elements.metricInvalid.textContent = formatPercent(summary.invalidRate);
    elements.metricInvalidNote.textContent = summary.invalidRate >= 10
      ? "无效比例偏高，请检查解析错误"
      : "解析质量正常";
    elements.invalidCard.classList.toggle("has-warning", summary.invalidRate >= 10);

    renderTimeline(report, formatter);
    renderStatus(report);
    renderRanking(elements.ipTableBody, report.topIPs, "ip");
    renderRanking(elements.pathTableBody, report.topPaths, "path");
    renderQuality(report);

    elements.footerGenerated.textContent = metadata.generatedAt
      ? `报告生成于 ${formatDateTime(metadata.generatedAt, formatter)}`
      : "报告生成时间未知";
  }

  function resolveWarning(metadata) {
    if (metadata.warning && !metadata.warning.includes("%!")) {
      return metadata.warning;
    }
    const invalidRate = percentage(metadata.invalidLines, metadata.totalLines);
    if (invalidRate >= 10) {
      return `无效日志比例为 ${formatPercent(invalidRate)}，统计结果可能不完整。`;
    }
    return "";
  }

  function renderTimeline(report, formatter) {
    const buckets = groupBuckets(report.timeBuckets, 56);
    elements.timelineChart.replaceChildren();

    if (buckets.length === 0) {
      const empty = document.createElement("div");
      empty.className = "chart-empty";
      empty.textContent = "报告中暂无时间桶数据";
      elements.timelineChart.append(empty);
      elements.timelineCaption.textContent = "检查后端 time_buckets 输出";
      setPeakText("暂无数据");
      return;
    }

    const maxCount = Math.max(...buckets.map((item) => item.count), 1);
    const peak = pickPeakBucket(buckets);
    const peakTime = peak ? peak.date.getTime() : -1;
    elements.timelineChart.style.minWidth = `${Math.max(620, buckets.length * 28)}px`;

    for (const bucket of buckets) {
      const column = document.createElement("div");
      column.className = "chart-column";
      column.title = `${formatDateTime(bucket.date, formatter)} · ${formatNumber(bucket.count)} 次`;
      if (bucket.date.getTime() === peakTime) {
        column.classList.add("is-peak");
      }

      const wrap = document.createElement("div");
      wrap.className = "chart-bar-wrap";

      const bar = document.createElement("span");
      bar.className = "chart-bar";
      const ratio = bucket.count / maxCount;
      bar.style.height = `${Math.max(4, Math.round(ratio * 162))}px`;
      wrap.append(bar);

      const label = document.createElement("span");
      label.className = "chart-label";
      label.textContent = formatAxisLabel(bucket.date, formatter);

      column.append(wrap, label);
      elements.timelineChart.append(column);
    }

    elements.timelineChart.setAttribute(
      "aria-label",
      `访问量时间趋势，共 ${buckets.length} 个时间桶，峰值 ${formatNumber(peak ? peak.count : 0)} 次`
    );
    elements.timelineCaption.textContent = `${buckets.length} 个时间段 · ${formatDuration(report.metadata.timeBucket)}分桶`;
    setPeakText(peak ? `${formatDateTime(peak.date, formatter)} · ${formatNumber(peak.count)} 次` : "暂无数据");
  }

  function setPeakText(value) {
    const strong = elements.peakPeriod.querySelector("strong");
    strong.textContent = value;
  }

  function groupBuckets(buckets, maxBuckets) {
    if (buckets.length <= maxBuckets) {
      return buckets;
    }

    const groupSize = Math.ceil(buckets.length / maxBuckets);
    const grouped = [];
    for (let index = 0; index < buckets.length; index += groupSize) {
      const chunk = buckets.slice(index, index + groupSize);
      const count = chunk.reduce((sum, item) => sum + item.count, 0);
      grouped.push({
        start: chunk[0].start,
        date: chunk[0].date,
        count
      });
    }
    return grouped;
  }

  function pickPeakBucket(buckets) {
    if (!buckets || buckets.length === 0) {
      return null;
    }
    return buckets.reduce((peak, item) => (item.count > peak.count ? item : peak), buckets[0]);
  }

  function renderStatus(report) {
    const classes = report.statusClasses;
    const total = classes.reduce((sum, item) => sum + item.count, 0);
    elements.statusLegend.replaceChildren();
    elements.statusTotal.textContent = formatNumber(total);

    if (classes.length === 0 || total === 0) {
      elements.statusDonut.style.background = "conic-gradient(#e7ebe8 0 100%)";
      elements.statusDonut.setAttribute("aria-label", "暂无状态码数据");
      const empty = document.createElement("div");
      empty.className = "legend-row";
      empty.textContent = "暂无状态码数据";
      elements.statusLegend.append(empty);
      return;
    }

    let cursor = 0;
    const segments = [];
    const codeMap = new Map();
    for (const code of report.statusCodes) {
      const category = `${Math.floor(code.status_code / 100)}xx`;
      if (!codeMap.has(category)) {
        codeMap.set(category, []);
      }
      codeMap.get(category).push(String(code.status_code));
    }

    for (const item of classes) {
      const share = item.count / total * 100;
      const end = cursor + share;
      const color = STATUS_COLORS[item.category] || STATUS_COLORS["1xx"];
      segments.push(`${color} ${cursor.toFixed(2)}% ${end.toFixed(2)}%`);
      cursor = end;

      const row = document.createElement("div");
      row.className = "legend-row";
      const codes = codeMap.get(item.category);
      if (codes && codes.length) {
        row.title = `包含状态码 ${codes.join("、")}`;
      }

      const dot = document.createElement("span");
      dot.className = "legend-dot";
      dot.style.background = color;

      const name = document.createElement("span");
      name.className = "legend-name";
      name.textContent = item.category;

      const rule = document.createElement("span");
      rule.className = "legend-rule";

      const count = document.createElement("span");
      count.className = "legend-count";
      count.textContent = `${formatNumber(item.count)} · ${formatPercent(share)}`;

      row.append(dot, name, rule, count);
      elements.statusLegend.append(row);
    }

    elements.statusDonut.style.background = `conic-gradient(${segments.join(", ")})`;
    const busiest = report.summary.busiestStatus;
    elements.statusDonut.setAttribute(
      "aria-label",
      busiest
        ? `状态码分类分布，最常见的状态码是 ${busiest.status_code}`
        : "状态码分类分布"
    );
  }

  function renderRanking(tbody, items, type) {
    tbody.replaceChildren();

    if (!items || items.length === 0) {
      const row = document.createElement("tr");
      row.className = "empty-row";
      const cell = document.createElement("td");
      cell.colSpan = 4;
      cell.textContent = type === "ip" ? "暂无 IP 排名数据" : "暂无路径排名数据";
      row.append(cell);
      tbody.append(row);
      return;
    }

    const maxCount = Math.max(...items.map((item) => item.count), 1);

    items.forEach((item, index) => {
      const row = document.createElement("tr");

      const rankCell = document.createElement("td");
      const rank = document.createElement("span");
      rank.className = `rank-number${index === 0 ? " is-top" : ""}`;
      rank.textContent = String(index + 1);
      rankCell.append(rank);

      const nameCell = document.createElement("td");
      const name = document.createElement("span");
      name.className = type === "ip" ? "address" : "path";
      name.textContent = type === "ip" ? item.ip : item.path;
      name.title = name.textContent;
      nameCell.append(name);

      const countCell = document.createElement("td");
      countCell.className = "count-cell";
      const count = document.createElement("span");
      count.className = "count-number";
      count.textContent = formatNumber(item.count);
      const track = document.createElement("div");
      track.className = "mini-track";
      const fill = document.createElement("span");
      fill.style.width = `${Math.max(2, item.count / maxCount * 100)}%`;
      track.append(fill);
      countCell.append(count, track);

      const ratioCell = document.createElement("td");
      ratioCell.className = "numeric ratio-cell";
      ratioCell.textContent = formatPercent(item.percentage);

      row.append(rankCell, nameCell, countCell, ratioCell);
      tbody.append(row);
    });
  }

  function renderQuality(report) {
    const { metadata, summary } = report;
    const validRate = clamp(100 - summary.invalidRate, 0, 100);

    elements.qualityBadge.textContent = `${formatPercent(validRate)} 有效`;
    elements.qualityBadge.classList.toggle("has-warning", summary.invalidRate >= 10);
    elements.qualityTotal.textContent = formatNumber(metadata.totalLines);
    elements.qualityParsed.textContent = formatNumber(metadata.parsedLines);
    elements.qualityFiltered.textContent = formatNumber(metadata.filteredLines);
    elements.qualityInvalid.textContent = formatNumber(metadata.invalidLines);
    elements.qualityProgressFill.style.width = `${clamp(summary.invalidRate, 0, 100)}%`;

    elements.errorTableBody.replaceChildren();
    if (metadata.errorSamples.length === 0) {
      const row = document.createElement("tr");
      row.className = "empty-row";
      const cell = document.createElement("td");
      cell.colSpan = 2;
      cell.textContent = "没有可展示的解析错误样本";
      row.append(cell);
      elements.errorTableBody.append(row);
      return;
    }

    for (const issue of metadata.errorSamples.slice(0, 8)) {
      const row = document.createElement("tr");
      const lineCell = document.createElement("td");
      lineCell.className = "line-number";
      lineCell.textContent = `#${formatNumber(issue.line)}`;
      const messageCell = document.createElement("td");
      messageCell.className = "error-message";
      messageCell.textContent = issue.message;
      row.append(lineCell, messageCell);
      elements.errorTableBody.append(row);
    }
  }

  function createDateFormatter(timeZone) {
    const options = {
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
      hour12: false
    };
    try {
      return new Intl.DateTimeFormat("zh-CN", { ...options, timeZone });
    } catch {
      return new Intl.DateTimeFormat("zh-CN", options);
    }
  }

  function formatDateTime(value, formatter) {
    const date = value instanceof Date ? value : new Date(value);
    if (Number.isNaN(date.getTime())) {
      return "未知时间";
    }
    return formatter.format(date).replace(/\//g, "-");
  }

  function formatAxisLabel(date, formatter) {
    const parts = formatter.formatToParts(date);
    const values = Object.fromEntries(parts.map((part) => [part.type, part.value]));
    return `${values.hour || "00"}:${values.minute || "00"}`;
  }

  function formatRange(start, end, formatter) {
    if (!start && !end) {
      return "报告未提供时间范围";
    }
    if (start && end) {
      return `${formatDateTime(start, formatter)} 至 ${formatDateTime(end, formatter)}`;
    }
    return start
      ? `从 ${formatDateTime(start, formatter)}`
      : `截至 ${formatDateTime(end, formatter)}`;
  }

  function formatDuration(raw) {
    const value = String(raw || "");
    if (value === "24h0m0s") {
      return "1 天";
    }
    const hours = value.match(/(\d+)h/);
    const minutes = value.match(/(\d+)m/);
    const seconds = value.match(/(\d+)s/);
    if (hours && Number(hours[1]) > 0) {
      return `${Number(hours[1])} 小时`;
    }
    if (minutes && Number(minutes[1]) > 0) {
      return `${Number(minutes[1])} 分钟`;
    }
    if (seconds && Number(seconds[1]) > 0) {
      return `${Number(seconds[1])} 秒`;
    }
    return value || "未知分桶";
  }

  function formatNumber(value) {
    return new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 0 }).format(toFiniteNumber(value, 0));
  }

  function formatPercent(value) {
    return `${toFiniteNumber(value, 0).toFixed(2)}%`;
  }

  function percentage(count, total) {
    if (!total || total <= 0) {
      return 0;
    }
    return clamp(count / total * 100, 0, 100);
  }

  function statusCategoryIndex(category) {
    const index = STATUS_ORDER.indexOf(category);
    return index === -1 ? STATUS_ORDER.length : index;
  }

  function toFiniteNumber(value, fallback) {
    const numeric = Number(value);
    return Number.isFinite(numeric) ? numeric : fallback;
  }

  function clamp(value, min, max) {
    return Math.min(max, Math.max(min, value));
  }

  function text(value, fallback) {
    return typeof value === "string" && value.trim() ? value : fallback;
  }

  function asArray(value) {
    return Array.isArray(value) ? value : [];
  }

  function isObject(value) {
    return Boolean(value) && typeof value === "object" && !Array.isArray(value);
  }

  function showToast(message, isError = false) {
    window.clearTimeout(toastTimer);
    elements.toast.textContent = message;
    elements.toast.classList.toggle("is-error", isError);
    elements.toast.classList.add("is-visible");
    toastTimer = window.setTimeout(() => {
      elements.toast.classList.remove("is-visible");
    }, 3200);
  }
})();
