// 本科评教（pjxt.seu.edu.cn 的 wspjyyapp 应用）只读查询。
// 全部请求都在页面上下文里发，用页面自己的会话；只发应用自己的查询接口，
// 不点任何按钮、不填任何输入框、不发任何写请求。接口地址与参数取应用自己的模块脚本。

const evaluationOrigin = "https://pjxt.seu.edu.cn";
const evaluationEntry = evaluationOrigin + "/pjfwapp/sys/wspjyyapp/*default/index.do";
const evaluationSpace = "东南大学本科评教查询";
const evaluationService = "本科评教";
const evaluationModulePath = "/pjfwapp/sys/wspjyyapp/modules/xspj";

// 只读白名单：脚本里出现的接口只能是这些查询接口。
const evaluationEndpoints = Object.freeze({
  term: evaluationModulePath + "/cxxtcs.do",
  serverTime: evaluationModulePath + "/cxdqfwqsj.do",
  terms: evaluationModulePath + "/xnxqzd.do",
  pendingCounts: evaluationModulePath + "/cxxspjwcqk.do",
  historyCounts: evaluationModulePath + "/cxxslsjlsl.do",
  unreadFeedback: evaluationModulePath + "/cxwckfksl.do",
  questionnaires: evaluationModulePath + "/cxdwpj.do",
});
const evaluationAllowedPaths = Object.freeze(Object.values(evaluationEndpoints));

// 应用自己用来取当前评教学年学期的查询条件。
const evaluationTermSetting = JSON.stringify([
  { name: "CSDM", value: "PJGLPJSJ", builder: "equal", linkOpt: "AND" },
  { name: "ZCSDM", value: "PJXNXQ", builder: "m_value_equal", linkOpt: "AND" },
]);
// 学年学期字典的排序参数（应用自己用的）。
const evaluationTermOrder = "-PX";
// 问卷列表的固定筛选：期末评教（学生评教）、只取已开放且已发布的问卷。
const evaluationListFilters = Object.freeze({ PGLXDM: "01", SFKF: "1", SFFB: "1" });

// 各查询结果的行字段：取自应用自己的模块脚本，尚未在会话里实测（核验会话里应用不可访问）。
const evaluationFields = Object.freeze({
  term: ["CSZA", "CSZB", "BZ"],
  serverTime: ["CURRTIME"],
  pendingCounts: ["XSPJSL", "STPJSL", "GCXPJSL", "KTPJSL", "WPS", "YPS", "ZS"],
  historyCounts: ["XSPJSL", "GCXPJSL", "KTPJSL", "YPS"],
  unreadFeedback: ["NUM"],
  questionnaires: [
    "WJDM", "WJMC", "WJMC_EN", "PCDM", "PGLXDM", "PJFS", "KSSJ", "JSSJ", "SFPG", "SFWC", "PJYS",
    "BPJS", "ZGTSFBT", "WJTJHSFKXG", "CGJSS", "CGFS", "BCGBL", "DZTDFBCGBL", "PCWXTS", "PCWXTS_EN",
    "JXBID", "SFYXZDFQPJ", "KXH", "BPR", "PGNR", "WXTS", "WXTS_EN",
  ],
});

const evaluationFailureOrder = [
  "login_required", "origin_unverified", "app_forbidden", "endpoint_missing", "endpoint_not_allowed",
  "request_rejected", "request_failed", "response_unverified", "structure_unverified",
  "term_unverified", "fields_unverified",
];

function evaluationWorst(states) {
  for (const state of evaluationFailureOrder) {
    if (states.includes(state)) return state;
  }
  return null;
}

function evaluationNotes() {
  return [
    "接口地址、参数与行字段取自应用自己的模块脚本（wspjyyapp/modules/xspj），尚未在已登录会话里实测："
      + "核验会话里该应用对当前账号返回 403，因此各组的 fields_source 一律是 app_code_unverified。",
    "学年学期代码（CSZA）与名称（CSZB）由应用自己的系统参数查询给出；取不到时报 no_current_term，不猜学期。",
    "问卷列表只取期末评教（PGLXDM=01）且已开放、已发布的问卷；随堂评教与过程性评教只有数量，没有列表。",
    "分页语义未实测：按应用自己的调用不带分页参数；totalSize 大于返回行数时 truncated 置 true。",
    "各数量字段（XSPJSL/STPJSL/GCXPJSL/KTPJSL/WPS/YPS/ZS/NUM）的口径未实测：按原值输出。",
    "评教状态（SFPG/SFWC）与评教方式（PJFS）的枚举取值未实测：按原值输出。",
  ];
}

// 在页面上下文里把只读查询一次读完。函数体自包含（Ego page.evaluate 不传闭包）。
async function evaluationCollect(options) {
  if (location.origin !== options.origin) {
    return { state: "origin_unverified", href_origin: location.origin };
  }
  const headers = {
    Accept: "application/json, text/javascript, */*; q=0.01",
    "Content-Type": "application/x-www-form-urlencoded; charset=UTF-8",
    "X-Requested-With": "XMLHttpRequest",
  };
  const isObject = value => value !== null && typeof value === "object" && !Array.isArray(value);
  const codeOk = value => value === 0 || value === "0";
  const has = (row, field) => isObject(row) && Object.prototype.hasOwnProperty.call(row, field);

  // 应用自己的查询接口一律用空表单或参数表单 POST。
  const post = async (path, params) => {
    if (!options.allowed.includes(path)) return { state: "endpoint_not_allowed", endpoint: path };
    const body = new URLSearchParams();
    for (const [key, value] of Object.entries(params ?? {})) body.set(key, String(value));
    let response = null;
    try {
      response = await fetch(path, { method: "POST", credentials: "include", headers, body: body.toString() });
    } catch {
      return { state: "request_failed", reason: "network", endpoint: path };
    }
    const status = typeof response?.status === "number" ? response.status : null;
    let text = "";
    try { text = await response.text(); } catch { return { state: "request_failed", status, endpoint: path }; }
    if (status === 401) return { state: "login_required", reason: "http_401", endpoint: path };
    if (status === 403) return { state: "app_forbidden", status, endpoint: path };
    if (status === 404) return { state: "endpoint_missing", status, endpoint: path };
    if (typeof status !== "number" || status < 200 || status >= 300) {
      return { state: "request_failed", status, endpoint: path };
    }
    let payload = null;
    try { payload = JSON.parse(text); } catch { return { state: "response_unverified", status, endpoint: path }; }
    if (!isObject(payload)) return { state: "response_unverified", status, endpoint: path };
    if (!codeOk(payload.code)) {      return {
        state: "request_rejected", endpoint: path, code: payload.code ?? null,
        msg: typeof payload.msg === "string" ? payload.msg.slice(0, 200) : null,
      };
    }
    const datas = payload.datas;
    return { state: "json", status, endpoint: path, payload, datas };
  };

  // 应用自己的信封：{code, datas: {<名字>: {extParams, pageSize, rows, totalSize}}}。
  // fields 为数组时按声明字段整形；为 null 时整行原样输出（字段名未实测）。
  const group = (reply, datasKey, groupKey, fields) => {
    const endpoint = reply.endpoint ?? null;
    if (reply.state !== "json") {
      return {
        key: groupKey, state: reply.state, endpoint,
        status: reply.status ?? null, reason: reply.reason ?? null,
        code: reply.code ?? null, msg: reply.msg ?? null,
      };
    }
    const datas = reply.datas;
    if (!isObject(datas) || !isObject(datas[datasKey])) {
      return {
        key: groupKey, state: "structure_unverified", endpoint, reason: "datas_missing",
        keys: Object.keys(reply.payload).sort(),
      };
    }
    const node = datas[datasKey];
    const rows = node.rows;
    if (!Array.isArray(rows)) {
      return {
        key: groupKey, state: "structure_unverified", endpoint, reason: "rows_missing",
        keys: Object.keys(node).sort(),
      };
    }
    const totalSize = typeof node.totalSize === "number" ? node.totalSize : null;
    if (rows.length === 0 && totalSize !== null && totalSize !== 0) {
      return {
        key: groupKey, state: "structure_unverified", endpoint, reason: "empty_without_zero_total",
        total_size: totalSize,
      };
    }
    if (rows.some(row => !isObject(row))) {
      return { key: groupKey, state: "fields_unverified", endpoint, reason: "row_not_object" };
    }
    const expected = Array.isArray(fields) ? fields : null;
    const missing = expected ? expected.filter(field => !rows.some(row => has(row, field))) : [];
    const shaped = rows.map(row => {
      if (!expected) return row;
      const out = {};
      for (const field of expected) out[field] = has(row, field) ? row[field] : null;
      const extra = Object.keys(row).filter(field => !expected.includes(field)).sort();
      if (extra.length) out.extra_fields = extra;
      return out;
    });
    return {
      key: groupKey, state: "ok", endpoint,
      code: reply.payload.code,
      total_size: totalSize,
      page_size: typeof node.pageSize === "number" ? node.pageSize : null,
      ext_params: isObject(node.extParams)
        ? { code: node.extParams.code ?? null, total_page: node.extParams.totalPage ?? null }
        : null,
      empty: shaped.length === 0,
      rows: shaped,
      missing_fields: missing,
      fields_source: expected ? "app_code_unverified" : "unverified",
    };
  };

  // 1) 当前评教学年学期：取不到就报 no_current_term，不去猜学期。
  const termReply = await post(options.endpoints.term, { setting: options.termSetting });
  const termGroup = group(termReply, "cxxtcs", "term", options.fields.term);
  if (termGroup.state !== "ok") {
    return { state: termGroup.state, endpoint: termGroup.endpoint ?? null, term: termGroup };
  }
  const termExt = termGroup.ext_params;
  if (!termExt || termExt.code !== 1) {
    return {
      state: "term_unverified", endpoint: termGroup.endpoint,
      reason: "ext_params_code", term: termGroup,
    };
  }
  if (!termGroup.rows.length || !termGroup.rows[0].CSZA) {
    return { state: "no_current_term", endpoint: termGroup.endpoint, term: termGroup };
  }
  const termCode = termGroup.rows[0].CSZA;

  // 2) 其余只读查询。
  const serverTime = group(
    await post(options.endpoints.serverTime, {}), "cxdqfwqsj", "server_time", options.fields.serverTime);
  const terms = group(
    await post(options.endpoints.terms, { "*order": options.termOrder }), "xnxqzd", "terms", null);
  const pendingCounts = group(
    await post(options.endpoints.pendingCounts, { XNXQDM: termCode }),
    "cxxspjwcqk", "counts.pending", options.fields.pendingCounts);
  const historyCounts = group(
    await post(options.endpoints.historyCounts, { XNXQDM: termCode }),
    "cxxslsjlsl", "counts.history", options.fields.historyCounts);
  const unreadFeedback = group(
    await post(options.endpoints.unreadFeedback, {}),
    "cxwckfksl", "counts.unread_feedback", options.fields.unreadFeedback);
  const pending = group(
    await post(options.endpoints.questionnaires, {
      XNXQDM: termCode, SFPG: "0", ...options.listFilters,
    }), "cxdwpj", "pending", options.fields.questionnaires);
  const history = group(
    await post(options.endpoints.questionnaires, {
      XNXQDM: termCode, SFPG: "1", ...options.listFilters,
    }), "cxdwpj", "history", options.fields.questionnaires);

  return {
    state: "ok",
    term: {
      code: termGroup.rows[0].CSZA,
      name: termGroup.rows[0].CSZB ?? null,
      name_en: termGroup.rows[0].BZ ?? null,
      source: termGroup.endpoint,
    },
    server_time: serverTime,
    terms,
    counts: { pending: pendingCounts, history: historyCounts, unread_feedback: unreadFeedback },
    pending,
    history,
  };
}

function evaluationHint(state) {
  if (state === "app_forbidden") {
    return "应用对当前会话返回 403：会话里可能没有该应用的权限，或会话已过期；先运行 seu-cli login --auto 再试。";
  }
  if (state === "no_current_term") {
    return "服务端没有给出当前评教学年学期，因此不查列表。";
  }
  return null;
}

async function evaluationPage(task, newSpace) {
  const tabs = await task.tabs();
  const serviceTabs = tabs.filter(tab => {
    try {
      const url = new URL(tab.url);
      return url.origin === evaluationOrigin || (url.protocol === "https:" && authHosts.includes(url.hostname));
    } catch {
      return false;
    }
  });
  const blank = tabs.length === 1 && tabs[0].url === "about:blank";
  const fresh = newSpace && tabs.length === 1 && (await task.pages()).length === 1;
  let target = serviceTabs.length === 1 ? serviceTabs[0] : null;
  if (!target && !serviceTabs.length && (blank || fresh)) target = tabs[0];
  if (!target) {
    return { state: "evaluation_tab_ambiguous", tabs: tabs.length, service_tabs: serviceTabs.length };
  }
  const page = target.label ? task.page(target.label) : await task.adopt(target.page);
  return { state: "ok", page };
}

function evaluationFailureOf(key, node) {
  if (!node || node.state === "ok") return null;
  return {
    group: key,
    state: node.state,
    endpoint: node.endpoint ?? null,
    reason: node.reason ?? null,
    status: node.status ?? null,
    code: node.code ?? null,
  };
}

async function run() {
  const lookup = await lookupTask(evaluationSpace, "evaluation_space_missing");
  if (!lookup) return;
  const { task, newSpace } = lookup;
  try {
    const picked = await evaluationPage(task, newSpace);
    if (picked.state !== "ok") {
      emit({ ...picked, space: task.spaceId, new_space: newSpace });
      return;
    }
    if (await open(picked.page, evaluationEntry)) {
      await task.handOff();
      emit({
        state: "login_required", entry: evaluationEntry,
        space: task.spaceId, new_space: newSpace,
      });
      return;
    }
    const collected = await picked.page.evaluate(evaluationCollect, {
      origin: evaluationOrigin,
      endpoints: evaluationEndpoints,
      allowed: evaluationAllowedPaths,
      termSetting: evaluationTermSetting,
      termOrder: evaluationTermOrder,
      listFilters: evaluationListFilters,
      fields: evaluationFields,
    }).catch(() => null);
    if (!collected) {
      emit({
        state: "browser_error", entry: evaluationEntry,
        space: task.spaceId, new_space: newSpace,
      });
      return;
    }
    if (collected.state !== "ok") {
      emit({
        ...collected, service: evaluationService, entry: evaluationEntry,
        hint: evaluationHint(collected.state),
        space: task.spaceId, new_space: newSpace,
      });
      return;
    }
    const groups = [
      ["server_time", collected.server_time],
      ["terms", collected.terms],
      ["counts.pending", collected.counts.pending],
      ["counts.history", collected.counts.history],
      ["counts.unread_feedback", collected.counts.unread_feedback],
      ["pending", collected.pending],
      ["history", collected.history],
    ];
    const failures = groups.map(([key, node]) => evaluationFailureOf(key, node)).filter(Boolean);
    const truncated = [collected.pending, collected.history].some(
      node => node.state === "ok" && typeof node.total_size === "number" && node.total_size > node.rows.length);
    const state = evaluationWorst(failures.map(failure => failure.state)) ?? (truncated ? "partial" : "ok");
    if (state === "login_required") await task.handOff();
    emit({
      state,
      service: evaluationService,
      entry: evaluationEntry,
      app: "wspjyyapp",
      module: "xspj",
      term: collected.term,
      server_time: collected.server_time,
      terms: collected.terms,
      counts: collected.counts,
      pending: collected.pending,
      history: collected.history,
      failures,
      truncated,
      pagination_semantics: "unverified",
      notes: evaluationNotes(),
      space: task.spaceId,
      new_space: newSpace,
    });
  } catch {
    emit({ state: "browser_error", entry: evaluationEntry, space: task.spaceId, new_space: newSpace });
  }
}
try { await run(); }
catch { emit({ state: "browser_error", space: input.space ?? null, new_space: false }); }
