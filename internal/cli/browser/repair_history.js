
const historySpace = "东南大学报修记录";
const historyOrigin = "https://jsjb.seu.edu.cn";
const historyAuthOrigin = "https://auth.seu.edu.cn";
const historyHomePath = "/h5/";
const historyMyPath = "/h5/pages/my/My";
const historyRecordPath = "/h5/pages/repair/repairRecord/RepairRecord";
const historyStatuses = ["待受理", "办理中", "待评价", "已评价", "已取消"];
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

function historyView({ origin, recordPath, wanted, baseline }) {
  if (location.origin !== origin) return { state: "origin_unverified", path: location.pathname };
  if (location.pathname !== recordPath) return { state: "route_unverified", path: location.pathname };
  const requestCount = performance.getEntriesByType("resource").filter(request =>
    request.name.startsWith(origin + "/")
    && ["xmlhttprequest", "fetch"].includes(request.initiatorType)
    && request.responseStatus >= 200 && request.responseStatus < 300).length;
  const load = { documentStarted: performance.timeOrigin, requestCount };
  // 每次选择状态都会新增一条同源成功请求；没有新请求说明列表还是旧状态的数据。
  if (baseline && (load.documentStarted !== baseline.documentStarted || requestCount <= baseline.requestCount)) {
    return null;
  }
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
      const signature = JSON.stringify([view.empty, view.records]);
      if (signature === previous) return view;
      previous = signature;
    } else {
      previous = null;
    }
    await new Promise(resolve => setTimeout(resolve, 250));
  }
  return { state: "stale_unverified" };
}

function historyLoad(origin) {
  return {
    documentStarted: performance.timeOrigin,
    requestCount: performance.getEntriesByType("resource").filter(request =>
      request.name.startsWith(origin + "/")
      && ["xmlhttprequest", "fetch"].includes(request.initiatorType)
      && request.responseStatus >= 200 && request.responseStatus < 300).length,
  };
}

async function readHistory(page, wanted, timeout = 12000) {
  const route = () => page.evaluate(historyRoute).catch(() => null);
  const atAuth = async current => !current || current.origin === historyAuthOrigin || await atLogin(page);
  let current = await route();
  if (await atAuth(current)) return { state: "login_required" };
  if (current.origin !== historyOrigin) return { state: "origin_unverified", path: current.path };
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
    if (current.path === historyMyPath) {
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
  if (tabs.matches.length !== 1) return { state: "status_unverified", selected: tabs.selected };
  let baseline = null;
  if (tabs.selected[0] !== wanted) {
    baseline = await page.evaluate(historyLoad, historyOrigin);
    await page.click("css=.u-tab-item >> nth=" + tabs.matches[0], { label: "选择诉求状态" });
  }
  const view = await settleHistory(page, {
    origin: historyOrigin, recordPath: historyRecordPath, wanted, baseline,
  }, timeout);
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
