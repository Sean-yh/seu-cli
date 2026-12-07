
const repairSpaceName = "东南大学报修";
const spaces = await listTaskSpaces();
// 挑空间与所有权状态机只有 campus.js 一份：这里只负责把它算出来的结论落到报修自己的口径上。
const existing = findSpace(spaces, repairSpaceName, input.space);
const result = (state, space, extra = {}) =>
  console.log("SEU_CLI_RESULT " + JSON.stringify({ state, space, ...extra }));
const repairPath = "/h5/pages/repair/addRepair/AddRepair";
const conversationPath = "/h5/pages/conversation/Conversation";
const campusOrigin = "https://jsjb.seu.edu.cn";
// 统一认证可能落在三个域名中的任何一个：全部按认证页处理，与 campus.js 的 authHosts 保持一致。
const authOrigins = authHosts.map(host => "https://" + host);
const exactText = label => "text=" + JSON.stringify(label);

async function repairPage() {
  const decision = decideSpace(existing, {
    name: repairSpaceName, space: input.space, resume: input.resume, missingState: "space_missing",
  });
  // 编号命中但那个空间不是报修的：报修自己的口径是 wrong_space 并带上那个空间的编号，
  // 共享状态机只按「找不到」报编号，所以这一格留在本地。
  if (decision.action === "missing" && existing) {
    result("wrong_space", existing.id);
    return;
  }
  if (decision.action === "missing" || decision.action === "blocked") {
    result(decision.state, decision.space);
    return;
  }

  const task = decision.action === "create" ? await taskSpace(repairSpaceName)
    : decision.action === "takeover" ? await takeOverTaskSpace(decision.space)
    : decision.action === "claim" ? await claimTaskSpace(decision.space)
    : await taskSpace(decision.space);
  announce(task, decision.newSpace);

  const tabs = await task.tabs();
  const serviceTabs = tabs.filter(tab => {
    try {
      return [campusOrigin, ...authOrigins].includes(new URL(tab.url).origin);
    } catch {
      return false;
    }
  });
  const blank = tabs.length === 1 && tabs[0].url === "about:blank";
  // 新建空间只有一个页面时，无论它的初始标签是什么（chrome://newtab/、about:blank
  // 或 Ego 自己的起始页），都当作可用的空白页；页面数不恰为 1 时一律不碰。
  const fresh = decision.newSpace && tabs.length === 1 && (await task.pages()).length === 1;
  let target = serviceTabs.length === 1 ? serviceTabs[0] : null;
  if (!target && !serviceTabs.length && (blank || fresh)) target = tabs[0];
  if (!target) {
    result("portal_tab_ambiguous", task.spaceId);
    return;
  }

  const page = target.label ? task.page(target.label) : await task.adopt(target.page);
  // open 会等单点登录的自动跳转走完，之后读到的才是最终落点。
  if (!serviceTabs.length) await open(page, input.url);

  const view = () => page.evaluate(() => ({
    origin: location.origin,
    host: location.hostname,
    path: location.pathname,
    subject: new URL(location.href).searchParams.get("subjectType"),
    home: [...document.querySelectorAll(".tabTitle")].some(
      element => element.textContent.trim() === "总务报修"),
    limited: [...document.querySelectorAll(".uni-modal")].some(
      element => element.textContent.includes("操作的太频繁") && element.getClientRects().length),
  }));
  // 从当前落点走到报修表单：首页 → 总务报修 → 工单报修。
  const advance = async () => {
    let current = await view();
    if (current.home && !current.limited && current.origin === campusOrigin) {
      await page.click(exactText("总务报修"), { label: "进入总务报修服务" });
      await page.waitForFunction(
        ({ path, hosts }) => location.pathname === path || hosts.includes(location.hostname),
        { path: conversationPath, hosts: authHosts }, { timeout: 10000 });
      current = await view();
    }
    if (current.path === conversationPath && current.subject === "zwc" && !current.limited) {
      await page.click('css=.sendType > uni-view:text-is("工单报修")', { label: "打开工单报修表单" });
      await page.waitForFunction(
        ({ path, hosts }) => location.pathname === path || hosts.includes(location.hostname),
        { path: repairPath, hosts: authHosts }, { timeout: 10000 });
      current = await view();
    }
    return current;
  };
  let current = await advance();
  // 途中经过认证页不算数：单点登录自己走完就从新的落点接着走，停在登录页才交给用户。
  for (let hops = 0; authHosts.includes(current.host) && hops < 3; hops++) {
    if (await atLogin(page)) {
      await task.handOff();
      result("login_required", task.spaceId);
      return;
    }
    current = await advance();
  }
  if (authHosts.includes(current.host)) {
    // 跳了好几轮还停在认证域名上：交给用户，不把半成品留在 Agent 手里。
    await task.handOff();
    result("login_required", task.spaceId, { reason: "sign_on_incomplete" });
    return;
  }
  if (current.limited) {
    result("rate_limited", task.spaceId);
    return;
  }
  if (current.origin !== campusOrigin || current.path !== repairPath || current.subject !== "zwc") {
    result("form_unverified", task.spaceId);
    return;
  }
  await page.waitForSelector("css=textarea.uni-textarea-textarea", { state: "visible", timeout: 6000 });
  if (!input.draft) {
    result("form_ready", task.spaceId, { page: page.label });
    return;
  }
  const fields = await prepare(page, input.draft);
  result("prepared", task.spaceId, { page: page.label, fields, submitted: false });
}

async function findFieldControl(page, label, css) {
  const indices = await page.evaluate(({label, css}) =>
    [...document.querySelectorAll(css)].flatMap((control, index) => {
      const name = control.closest(".uni-forms-item")?.querySelector(".uni-forms-item__label")?.textContent.trim();
      return name === label || name === "*" + label ? [index] : [];
    }), { label, css });
  if (indices.length !== 1) throw new Error("field_missing");
  return "css=" + css + " >> nth=" + indices[0];
}

function readFields(page) {
  return page.evaluate(() => {
    const all = [...document.querySelectorAll(".uni-forms-item")];
    const row = label => all.find(element => {
      const name = element.querySelector(".uni-forms-item__label")?.textContent.trim();
      return name === label || name === "*" + label;
    });
    const value = label => row(label)?.querySelector(".uni-forms-item__content")?.textContent.trim();
    const photo = row("拍照上传");
    return {
      campus: value("所属校区"),
      category: value("服务分类"),
      building: value("校区楼宇"),
      room: row("设施地点")?.querySelector("input")?.value,
      description: row("诉求描述")?.querySelector("textarea")?.value,
      urgency: value("是否紧急"),
      photo_required: Boolean(photo?.querySelector(".is-required")),
      photo_count: [...(photo?.querySelectorAll(".imgItem") ?? [])].filter(
        item => !item.matches(".upload") && !item.querySelector(".upload") && item.querySelector("uni-image,img")
      ).length,
    };
  });
}

async function prepare(page, draft) {
  let fields = await readFields(page);
  if (!fields.photo_required || !fields.campus || !fields.category || !fields.building) {
    throw new Error("unexpected_form_fields");
  }
  if (fields.campus !== draft.campus) {
    await page.click(await findFieldControl(page, "所属校区", ".uni-select"), { label: "打开所属校区选项" });
    await page.click(exactText(draft.campus), { label: "选择报修校区" });
    fields = await readFields(page);
  }
  if (fields.campus !== draft.campus) throw new Error("campus_unverified");
  if (fields.category !== draft.category) {
    await page.click(await findFieldControl(page, "服务分类", "uni-view.forms-item"), { label: "打开服务分类" });
    for (const level of draft.category.split(">")) {
      await page.click(exactText(level), { label: "选择报修分类" });
    }
    fields = await readFields(page);
  }
  if (fields.category !== draft.category) throw new Error("category_unverified");
  if (fields.building !== draft.building) {
    const buildingDrawer = await page.evaluate(() => [...document.querySelectorAll(".uni-popup")]
      .some(element => element.getClientRects().length && element.textContent.includes("选择校区楼宇")));
    if (!buildingDrawer) {
      await page.click(await findFieldControl(page, "校区楼宇", "uni-view.forms-item"), { label: "打开楼栋选择器" });
    }
    const search = "css=.uni-popup input.uni-input-input";
    await page.waitForSelector(search, { state: "visible", timeout: 6000 });
    await page.fill(search, draft.building);
    const buildingMatches = building => [...document.querySelectorAll('[role="treeitem"] .ly-radio')]
      .flatMap((radio, index) => radio.getClientRects().length && radio.closest('[role="treeitem"]')
        ?.querySelector(".ly-tree-node__label")?.textContent.trim() === building ? [index] : []);
    await page.waitForFunction(building => [...document.querySelectorAll(".ly-tree-node__label")]
      .some(label => label.getClientRects().length && label.textContent.trim() === building),
      draft.building, { timeout: 6000 });
    const matches = await page.evaluate(buildingMatches, draft.building);
    if (matches.length !== 1) throw new Error("building_ambiguous");
    await page.click('css=[role="treeitem"] .ly-radio >> nth=' + matches[0], { label: "勾选报修楼栋" });
    await page.click('css=.uni-popup uni-button:text-is("确定")', { label: "保存楼栋选择" });
    fields = await readFields(page);
  }
  if (fields.building !== draft.building) throw new Error("building_unverified");
  await page.fill(await findFieldControl(page, "设施地点", "input.uni-input-input"), draft.room);
  await page.fill(await findFieldControl(page, "诉求描述", "textarea.uni-textarea-textarea"), draft.description);
  fields = await readFields(page);
  if (["campus", "category", "building", "room", "description"].some(key => fields[key] !== draft[key])) {
    throw new Error("form_values_unverified");
  }
  return fields;
}

try {
  await repairPage();
} catch (error) {
  const message = /^(field_missing|unexpected_form_fields|campus_unverified|category_unverified|building_ambiguous|building_unverified|form_values_unverified)$/
    .test(error.message) ? error.message : error.name;
  result("browser_error", existing?.id ?? input.space, { reason: message });
}
