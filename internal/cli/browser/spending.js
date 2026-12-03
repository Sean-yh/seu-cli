
function billingView({ origin, pageNumber, previousLoad, previousRows }) {
  if (location.origin !== origin) return null;
  const requestCount = performance.getEntriesByType("resource").filter(request =>
    request.name.startsWith(origin + "/")
    && ["xmlhttprequest", "fetch"].includes(request.initiatorType)
    && request.responseStatus >= 200 && request.responseStatus < 300).length;
  const load = { documentStarted: performance.timeOrigin, requestCount };
  if (pageNumber === 0) return load;
  if (location.pathname !== "/campus-card-pc/billing") return null;
  const lastCount = load.documentStarted === previousLoad.documentStarted ? previousLoad.requestCount : 0;
  if (requestCount <= lastCount) return null;

  const table = document.querySelector(".el-table");
  const readText = node => node?.innerText.trim().replace(/\s+/g, " ") ?? "";
  const totalText = readText(document.querySelector(".el-pagination__total"));
  const totalMatch = totalText.match(/^共\s*(\d+)\s*条$/);
  const total = totalMatch ? Number(totalMatch[1]) : null;
  const pending = [...document.querySelectorAll(".el-loading-mask")].some(node => node.getClientRects().length);
  if (!table || pending || total === null) return null;

  const next = document.querySelector(".el-pagination .btn-next");
  const active = Number(readText(document.querySelector(".el-pager .active")));
  const body = [...table.querySelectorAll(".el-table__body-wrapper tbody tr")];
  if (total === 0 && pageNumber === 1 && !body.length && table.querySelector(".el-table__empty-text")) {
    return { load, total, next: false, rows: [] };
  }
  if (active !== pageNumber || !body.length || !next) return null;

  const headers = [...table.querySelectorAll(".el-table__header-wrapper th")].map(readText);
  const columns = ["内容", "金额", "支付方式", "入账时间"].map(label => headers.indexOf(label));
  if (columns.includes(-1) || body.some(row => row.cells.length !== headers.length)) return null;
  const rows = body.map(row => columns.map(index => readText(row.cells[index])));
  if (previousRows?.length === rows.length && rows.every((row, index) =>
    row.every((cell, column) => cell === previousRows[index][column]))) return null;
  return { load, total, next: !next.disabled, rows };
}

async function readBilling(page) {
  const origin = input.card_origin;
  const previousLoad = await page.evaluate(billingView, { origin, pageNumber: 0 });
  if (!previousLoad) return { state: await atLogin(page) ? "login_required" : "billing_unavailable" };
  await page.click('text="账单"', { label: "打开校园卡账单" });
  const options = {
    origin,
    pageNumber: 1,
    previousLoad,
  };
  const records = [];
  let first = null;
  let lastTimestamp = null;
  let count = 0;

  while (true) {
    await page.waitForFunction(billingView, options, { timeout: 12000 }).catch(() => {});
    const view = await page.evaluate(billingView, options).catch(() => null);
    if (!view) return { state: await atLogin(page) ? "login_required" : "billing_unavailable" };
    first ??= view;
    count += view.rows.length;
    const expected = Math.min(first.rows.length, view.total - (options.pageNumber - 1) * first.rows.length);
    if (view.total !== first.total || view.rows.length !== expected || view.next !== (count < view.total)) {
      return { state: "billing_changed_during_read" };
    }

    let olderThanStart = false;
    for (const [description, amount, payment, posted] of view.rows) {
      const parts = posted.match(/^(今天|昨天|\d{4}-\d{2}-\d{2}) (\d{2}:\d{2}:\d{2})$/);
      if (!parts) return { state: "billing_time_unrecognized" };
      const date = parts[1] === "今天" ? input.today : parts[1] === "昨天" ? input.yesterday : parts[1];
      const time = parts[2];
      const timestamp = date + " " + time;
      if (lastTimestamp && lastTimestamp < timestamp) return { state: "billing_order_unverified" };
      lastTimestamp = timestamp;
      if (date < input.start) olderThanStart = true;
      if (date >= input.start && date <= input.today) records.push({ date, time, description, amount, payment });
    }
    if (olderThanStart || !view.next) return { state: "ok", records };
    options.pageNumber += 1;
    options.previousLoad = view.load;
    options.previousRows = view.rows;
    await page.click("css=.el-pagination .btn-next", { label: "读取校园卡账单下一页" });
  }
}

async function run() {
  const lookup = await lookupTask("东南大学校园卡流水", "spending_space_missing");
  if (!lookup) return;
  const { task } = lookup;
  try {
    const portal = (await task.pages())[0] ?? await task.adopt((await task.tabs())[0].page);
    const opened = await openCampusCard(task, portal);
    const result = opened.state === "ok" ? await readBilling(opened.page) : opened;
    if (result.state === "login_required") await task.handOff();
    emit({ ...result, space: task.spaceId });
  } catch {
    emit({ state: "browser_error", space: task.spaceId });
  }
}
try { await run(); }
catch { emit({ state: "browser_error", space: input.space }); }
