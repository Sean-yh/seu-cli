
const tasksSpace = "东南大学个人中心待办";
const tasksOrigin = "https://todo.seu.edu.cn";
const tasksPath = "/h5/pages/my/TodoList";
const tasksUrl = tasksOrigin + tasksPath;
// 进入页面后默认选中「我的申请」。
const tasksViews = { pending: "我的待办", applications: "我的申请" };
// 列表请求路径来自真实页面；首屏固定 pageNum=1。
const tasksEndpoints = {
  "我的待办": "/api/v1/flow/flowTaskInfo/flowTaskInfos/my/todo/page",
  "我的申请": "/api/v1/flow/flowTaskInfo/flowTaskInfos/my/apply/page",
};
const tasksEmptyText = "暂无数据";

function tasksRoute() {
  return { origin: location.origin, path: location.pathname };
}

// 所选项以 .pc-tab-act 判定；只认唯一精确文本的标签。
function tasksTabs(wanted) {
  const tabs = [...document.querySelectorAll(".pc-tab-item")];
  return {
    matches: tabs.flatMap((tab, index) => tab.textContent.trim() === wanted ? [index] : []),
    selected: tabs.filter(tab => tab.classList.contains("pc-tab-act"))
      .map(tab => tab.textContent.trim()),
  };
}

// 采集同文档时间门槛（自包含）：documentStarted + performance.now()。
function tasksGate() {
  return { documentStarted: performance.timeOrigin, startedAt: performance.now() };
}

// 只认：同源 + 该路由 + 所选标签 + 这次页面自己发出的同源成功列表请求。
// 每张卡片只读项目名、服务来源和显示时间；.card-btn 是「查看」操作入口而不是状态，
// 不读它；也不读申请人、正文、链接或编号。未实际验证的字段一律省略。
// 函数体自包含（Ego page.evaluate 不传闭包）。
function tasksView({ origin, path, wanted, baseline, listPath, params, emptyText }) {
  if (location.origin !== origin) return { state: "origin_unverified" };
  if (location.pathname !== path) return { state: "route_unverified" };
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
  const tabs = [...document.querySelectorAll(".pc-tab-item")];
  const selected = tabs.filter(tab => tab.classList.contains("pc-tab-act"));
  if (selected.length !== 1 || selected[0].textContent.trim() !== wanted) return null;
  if ([...document.querySelectorAll('[class*="loading"]')].some(node => node.getClientRects().length)) return null;
  const emptyNode = document.querySelector(".common-empty");
  const emptyTextSeen = emptyNode && emptyNode.getClientRects().length
    ? emptyNode.textContent.trim() : null;
  const readCard = card => {
    const text = selector => card.querySelector(selector)?.textContent.trim().replace(/\s+/g, " ") ?? "";
    const name = text(".name");
    const source = text(".source");
    if (!name || !source) return null;
    // 只取显示时间；页面上没有就留空，不推算。
    const applyAt = text(".applyAt");
    return { name, source, apply_at: applyAt || null };
  };
  // 只读首批可见卡片；不点卡片、不点按钮。
  const cards = [...document.querySelectorAll(".list-wrapper > .card")]
    .filter(card => card.getClientRects().length);
  const records = cards.map(readCard);
  if (records.some(record => record === null)) return null;
  // 既没有卡片也没有精确的空标记，说明还在加载或结构不可核验。
  if (!records.length && emptyTextSeen !== emptyText) return null;
  if (records.length && emptyTextSeen) return { state: "list_ambiguous" };
  return { state: "ok", load, empty: !records.length, records };
}

// 连续两次读到相同结果才认为列表稳定。
async function settleTasks(page, options, timeout = 12000) {
  const deadline = Date.now() + timeout;
  let previous = null;
  while (Date.now() < deadline) {
    const view = await page.evaluate(tasksView, options).catch(() => null);
    if (view && view.state !== "ok") return view;
    if (view) {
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

function shapeTasks(view, data) {
  return {
    state: "ok",
    view,
    scope: "first_visible_page",
    records: data.records,
    count: data.records.length,
  };
}

async function readTasks(page, view, timeout = 12000) {
  const wanted = tasksViews[view];
  if (!wanted) return { state: "unknown_view" };
  const route = () => page.evaluate(tasksRoute).catch(() => null);
  let current = await route();
  if (await atLogin(page)) return { state: "login_required" };
  if (!current || current.origin !== tasksOrigin || current.path !== tasksPath) {
    await open(page, tasksUrl);
    current = await route();
    if (await atLogin(page)) return { state: "login_required" };
    if (!current || current.origin !== tasksOrigin || current.path !== tasksPath) {
      return { state: "route_unverified" };
    }
  }
  const tabs = await page.evaluate(tasksTabs, wanted);
  if (tabs.matches.length !== 1 || tabs.selected.length !== 1) {
    return { state: "tab_unverified", selected: tabs.selected };
  }
  const currentTab = tabs.selected[0];
  if (!Object.hasOwn(tasksEndpoints, wanted) || !Object.hasOwn(tasksEndpoints, currentTab)) {
    return { state: "tab_unverified", selected: tabs.selected };
  }
  const viewOptions = (tab, baseline) => ({
    origin: tasksOrigin, path: tasksPath, wanted: tab, baseline,
    listPath: tasksEndpoints[tab], params: { pageNum: "1" }, emptyText: tasksEmptyText,
  });
  // 先等当前选中标签的首屏真实匹配并稳定（零条匹配请求不会通过）。
  const first = await settleTasks(page, viewOptions(currentTab, null), timeout);
  if (first.state !== "ok") return first;
  if (currentTab === wanted) return shapeTasks(view, first);
  // 再采集 documentStarted 与 performance.now()，点目标标签，等这次页面自己的请求。
  const clickGate = await page.evaluate(tasksGate).catch(() => null);
  if (!clickGate) return { state: "stale_unverified" };
  await page.click("css=.pc-tab-item >> nth=" + tabs.matches[0], { label: "选择" + wanted });
  const settled = await settleTasks(page, viewOptions(wanted, clickGate), timeout);
  if (settled.state !== "ok") return settled;
  return shapeTasks(view, settled);
}

async function run() {
  const lookup = await lookupTask(tasksSpace, "tasks_space_missing");
  if (!lookup) return;
  const { task, newSpace } = lookup;
  try {
    const tabs = await task.tabs();
    const serviceTabs = tabs.filter(tab => {
      try {
        const url = new URL(tab.url);
        return url.origin === tasksOrigin || (url.protocol === "https:" && authHosts.includes(url.hostname));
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
      emit({ state: "tasks_tab_ambiguous", space: task.spaceId, new_space: newSpace });
      return;
    }
    const page = target.label ? task.page(target.label) : await task.adopt(target.page);
    if (!serviceTabs.length) await open(page, tasksUrl);
    const outcome = await readTasks(page, input.view);
    if (outcome.state === "login_required") await task.handOff();
    emit({ ...outcome, space: task.spaceId, new_space: newSpace });
  } catch {
    emit({ state: "browser_error", space: task.spaceId, new_space: newSpace });
  }
}
try { await run(); }
catch { emit({ state: "browser_error", space: input.space ?? null, new_space: false }); }
