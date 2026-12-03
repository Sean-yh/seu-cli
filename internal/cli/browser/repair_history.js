
const historySpace = "东南大学报修记录";
const historyOrigin = "https://jsjb.seu.edu.cn";
const historyAuthOrigin = "https://auth.seu.edu.cn";
const historyHomePath = "/h5/";
const historyMyPath = "/h5/pages/my/My";
const historyRecordPath = "/h5/pages/repair/repairRecord/RepairRecord";
// 真实页面只读验证：列表请求的 ResourceTiming pathname 固定为该路径。
const historyListPath = "/api/v1/workorder/woInfo/woInfos/my/page";
// 列表首屏固定 pageNum=1；状态→查询条件映射来自真实页面。
const historyStatusQuery = {
  "待受理": { pageNum: "1", status: "1", evaluateStatus: "0" },
  "办理中": { pageNum: "1", status: "2", evaluateStatus: "0" },
  "待评价": { pageNum: "1", status: "3", evaluateStatus: "0" },
  "已评价": { pageNum: "1", status: "3", evaluateStatus: "1" },
  "已取消": { pageNum: "1", status: "4", evaluateStatus: "0" },
};

const exactText = label => "text=" + JSON.stringify(label);

function historyRoute() {
  return { origin: location.origin, path: location.pathname };
}

function historyPathIs(path) {
  return location.pathname === path;
}

// 选中项以 computed fontWeight=700 判定，其他项为 400。
function historyTabs(wanted) {
  const tabs = [...document.querySelectorAll(".u-tab-item")];
  return {
    matches: tabs.flatMap((tab, index) => tab.textContent.trim() === wanted ? [index] : []),
    selected: tabs.filter(tab => getComputedStyle(tab).fontWeight === "700")
      .map(tab => tab.textContent.trim()),
  };
}

// 只认：同源 + 该列表路径 + 该状态查询条件 + 成功 HTTP 的 resource timing。
// 函数体自包含（Ego page.evaluate 不传闭包）。
function historyView({ origin, recordPath, wanted, baseline, listPath, params }) {
  if (location.origin !== origin) return { state: "origin_unverified", path: location.pathname };
  if (location.pathname !== recordPath) return { state: "route_unverified", path: location.pathname };
  const startedAt = baseline?.documentStarted === performance.timeOrigin ? baseline.startedAt : 0;
  const entries = performance.getEntriesByType("resource").filter(request => {
    if (request.startTime < startedAt || request.responseEnd <= 0) return false;
    if (!["xmlhttprequest", "fetch"].includes(request.initiatorType)) return false;
    if (!(request.responseStatus >= 200 && request.responseStatus < 300)) return false;
    let url;
    try { url = new URL(request.name); } catch { return false; }
    if (url.origin !== origin || url.pathname !== listPath) return false;
    return Object.entries(params).every(([key, value]) => url.searchParams.get(key) === value);
  });
  if (!entries.length) return null;
  const completed = entries.at(-1);
  const load = [performance.timeOrigin, entries.length, completed.startTime, completed.responseEnd];
  const tabs = [...document.querySelectorAll(".u-tab-item")];
  const selected = tabs.filter(tab => getComputedStyle(tab).fontWeight === "700");
  if (selected.length !== 1 || selected[0].textContent.trim() !== wanted) return null;
  if ([...document.querySelectorAll('[class*="loading"]')].some(node => node.getClientRects().length)) return null;
  const emptyNode = document.querySelector(".empty .no-data-text");
  const emptyText = emptyNode && emptyNode.getClientRects().length ? emptyNode.textContent.trim() : null;
  const readRecord = box => {
    const codeText = box.querySelector(".code")?.textContent.trim() ?? "";
    const code = codeText.match(/^诉求编号：\s*(\S+)$/)?.[1] ?? null;
    // 只提取稳定最小字段，诉求内容等正文不送进 driver 回执。
    const fields = {};
    for (const label of box.querySelectorAll(".content .min-label")) {
      const name = label.textContent.trim().replace(/[：:]$/, "");
      if (!["反馈日期", "服务组", "服务分类"].includes(name)) continue;
      fields[name] = label.parentElement?.querySelector(".value")?.textContent.trim() ?? "";
    }
    return { code, code_text: codeText, fields };
  };
  const records = [...document.querySelectorAll(".recordBox .recordList")].map(readRecord);
  // 既没有记录也没有“暂无数据”标记，说明还在加载或结构不可核验。
  if (!records.length && emptyText !== "暂无数据") return null;
  if (records.length && emptyText) return { state: "list_ambiguous" };
  return { state: "ok", load, empty: !records.length, records };
}

// 连续两次读到相同结果才认为列表稳定。
async function settleHistory(page, options, timeout = 12000) {
  const deadline = Date.now() + timeout;
  let previous = null;
  while (Date.now() < deadline) {
    const view = await page.evaluate(historyView, options).catch(() => null);
    if (view && view.state !== "ok") return view;
    if (view) {
      // 记录内容与列表请求时间点都连续两次一致才认为稳定。
      const signature = JSON.stringify([view.empty, view.records, view.load]);
      if (signature === previous) return view;
      previous = signature;
    } else {
      previous = null;
    }
    await new Promise(resolve => setTimeout(resolve, 250));
  }
  return { state: "stale_unverified" };
}

// 采集同文档时间门槛（自包含）：documentStarted + performance.now()。
function historyGate() {
  return { documentStarted: performance.timeOrigin, startedAt: performance.now() };
}

async function readHistory(page, wanted, timeout = 12000) {
  const route = () => page.evaluate(historyRoute).catch(() => null);
  const atAuth = async current => !current || current.origin === historyAuthOrigin || await atLogin(page);
  let current = await route();
  if (await atAuth(current)) return { state: "login_required" };
  if (current.origin !== historyOrigin) return { state: "origin_unverified", path: current.path };
  // 进入我的诉求前记录同文档时间门槛，避免同一 SPA 里更早的请求被误用。
  let navGate = null;
  if (current.path !== historyRecordPath) {
    if (!current.path.startsWith("/h5/")) return { state: "route_unverified", path: current.path };
    if (current.path !== historyHomePath) {
      await open(page, input.url);
      current = await route();
      if (await atAuth(current)) return { state: "login_required" };
      if (current.origin !== historyOrigin || current.path !== historyHomePath) {
        return { state: "route_unverified", path: current.path };
      }
    }
    await page.click(exactText("我的"), { label: "进入我的页面" });
    await page.waitForFunction(historyPathIs, historyMyPath, { timeout: 10000 }).catch(() => {});
    current = await route();
    if (current?.origin === historyOrigin && current.path === historyMyPath) {
      navGate = await page.evaluate(historyGate).catch(() => null);
      if (!navGate) return { state: "stale_unverified" };
      await page.click(exactText("我的诉求"), { label: "打开我的诉求" });
      await page.waitForFunction(historyPathIs, historyRecordPath, { timeout: 10000 }).catch(() => {});
      current = await route();
    }
    if (await atAuth(current)) return { state: "login_required" };
    if (current.origin !== historyOrigin || current.path !== historyRecordPath) {
      return { state: "route_unverified", path: current.path };
    }
  }
  const tabs = await page.evaluate(historyTabs, wanted);
  if (tabs.matches.length !== 1 || tabs.selected.length !== 1) {
    return { state: "status_unverified", selected: tabs.selected };
  }
  const currentStatus = tabs.selected[0];
  if (!Object.hasOwn(historyStatusQuery, wanted) || !Object.hasOwn(historyStatusQuery, currentStatus)) {
    return { state: "status_unverified", selected: tabs.selected };
  }
  const viewOptions = (status, baseline) => ({
    origin: historyOrigin, recordPath: historyRecordPath, wanted: status, baseline,
    listPath: historyListPath, params: historyStatusQuery[status],
  });
  // 先等当前选中状态的首屏真实匹配并稳定（零条匹配请求不会通过）。
  const first = await settleHistory(page, viewOptions(currentStatus, navGate), timeout);
  if (first.state !== "ok") return first;
  if (currentStatus === wanted) return { state: first.empty ? "empty" : "ok", status: wanted, records: first.records };
  // 再采集 documentStarted 与 performance.now()，点目标状态，等目标请求。
  const clickGate = await page.evaluate(historyGate).catch(() => null);
  if (!clickGate) return { state: "stale_unverified" };
  await page.click("css=.u-tab-item >> nth=" + tabs.matches[0], { label: "选择诉求状态" });
  const view = await settleHistory(page, viewOptions(wanted, clickGate), timeout);
  if (view.state !== "ok") return view;
  return { state: view.empty ? "empty" : "ok", status: wanted, records: view.records };
}

async function run() {
  const lookup = await lookupTask(historySpace, "history_space_missing");
  if (!lookup) return;
  const { task, newSpace } = lookup;
  try {
    const tabs = await task.tabs();
    const serviceTabs = tabs.filter(tab => {
      try {
        return [historyOrigin, historyAuthOrigin].includes(new URL(tab.url).origin);
      } catch {
        return false;
      }
    });
    const blank = tabs.length === 1 && tabs[0].url === "about:blank";
    // 新建空间的唯一初始标签是 chrome:，只在页面数也恰为 1 时接受。
    const fresh = newSpace && tabs.length === 1 && (await task.pages()).length === 1;
    let target = serviceTabs.length === 1 ? serviceTabs[0] : null;
    if (!target && !serviceTabs.length && (blank || fresh)) target = tabs[0];
    if (!target) {
      emit({ state: "history_tab_ambiguous", space: task.spaceId });
      return;
    }
    const page = target.label ? task.page(target.label) : await task.adopt(target.page);
    if (!serviceTabs.length) await open(page, input.url);
    const outcome = await readHistory(page, input.status);
    if (outcome.state === "login_required") await task.handOff();
    emit({ ...outcome, space: task.spaceId });
  } catch {
    emit({ state: "browser_error", space: task.spaceId });
  }
}
try { await run(); }
catch { emit({ state: "browser_error", space: input.space }); }
