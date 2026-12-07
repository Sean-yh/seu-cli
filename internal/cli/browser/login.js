// 统一认证登录、只读会话检查、收掉任务空间。
// 自包含：只用 ego-browser nodejs 运行时提供的全局函数，不引用 campus.js。
// input.action: "login"（交给用户登录）| "auto"（钥匙串凭据自动登录）| "session"（只读检查）| "logout"（收掉空间）
// 口令只在页面里填写：不写标准输出、不进命令行参数、不进日志。

const childProcess = await import("node:child_process");

const emit = value => console.log("SEU_CLI_RESULT " + JSON.stringify(value));
// 任务空间一拿到就报给 Go 侧：进程被超时杀掉时，只有本次新建的空间才会被收掉。
const announce = (task, newSpace) =>
  console.log("SEU_CLI_PROGRESS " + JSON.stringify({ space: task.spaceId, new_space: !!newSpace }));

const authHosts = ["auth.seu.edu.cn", "newids.seu.edu.cn", "ids.seu.edu.cn"];
const loginUrl = "https://auth.seu.edu.cn/dist/#/dist/main/login?service=https%3A%2F%2Fi.seu.edu.cn%2Flogin";
const probeUrl = "https://i.seu.edu.cn/";
const accountSelector = 'input[placeholder="一卡通号/唯一ID"]';
const passwordSelector = 'input[placeholder="请输入密码"]';
const captchaSelector = 'input[placeholder="请输入验证码"]';
const submitSelector = 'button:has-text("登 录")';
const spaceName = input.name || "东南大学统一认证登录";
// seu-cli 自己建的校园空间都以这个前缀命名：只读检查和收尾只碰这些空间。
const campusSpacePrefix = "东南大学";
// 单点登录自动跳转最长等这么久；途中地址一直在变就继续等。
const signOnTimeout = 15000;
// 认证页或带 ticket 的落地页上，地址连续这么久没再变，才认定它停住了。
const signOnSettle = 3000;
const signOnPoll = 100;

// 口令只存在这个数组里，用来把任何意外带出来的文本抹掉。
const secrets = [];
const scrub = text => secrets
  .reduce((out, secret) => (secret ? out.split(secret).join("[redacted]") : out), String(text ?? ""))
  .slice(0, 200);

// 认证域名上出现可见输入框，或本校页面上出现可见密码框，才是等用户操作的登录页。
// 统一认证会话仍有效时，子站的首次访问会自己走完「认证页 → 带 ticket 的落地页 → 目标页」。
// 函数体自包含（Ego page.evaluate 不传闭包），hosts 由调用方传入。
function signOnView(hosts) {
  const inputs = [...document.querySelectorAll('input:not([type="hidden"])')]
    .filter(field => field.getClientRects().length > 0);
  const href = location.href;
  const loaded = document.readyState === "complete";
  if (hosts.includes(location.hostname)) return { login: true, passing: inputs.length === 0, href, loaded };
  if (location.hostname.endsWith(".seu.edu.cn") && inputs.some(field => field.type === "password")) {
    return { login: true, passing: false, href, loaded };
  }
  const ticket = new URLSearchParams(location.search).has("ticket") || /ticket=/.test(location.hash);
  return { login: false, passing: ticket, href, loaded };
}

// 等单点登录的自动跳转走完再下结论：只有停在登录页不动才是真的需要登录。
async function atLogin(page, timeout = signOnTimeout) {
  const deadline = Date.now() + timeout;
  let passing = false;
  let href = null;
  let stillSince = Date.now();
  for (;;) {
    const view = await page.evaluate(signOnView, authHosts).catch(() => null);
    if (!view) {
      if (!passing) return false;
    } else if (!view.passing) {
      return view.login;
    } else {
      passing = true;
      if (view.href !== href || !view.loaded) {
        href = view.href;
        stillSince = Date.now();
      } else if (Date.now() - stillSince >= signOnSettle) {
        return view.login;
      }
    }
    if (Date.now() >= deadline) return !!view?.login;
    await new Promise(resolve => setTimeout(resolve, signOnPoll));
  }
}

// 自包含：认证域名和本校域名之外一律不算已登录。
function loggedIn() {
  const auth = ["auth.seu.edu.cn", "newids.seu.edu.cn", "ids.seu.edu.cn"];
  if (auth.includes(location.hostname)) return false;
  if (!location.hostname.endsWith("seu.edu.cn")) return false;
  return !document.querySelector('input[type="password"]');
}

// 选择器由调用方传进来：page.evaluate 不传闭包，函数体必须自包含。
function captchaVisible(selector) {
  const field = document.querySelector(selector);
  return !!field && field.getClientRects().length > 0;
}

function clickSubmit() {
  const button = [...document.querySelectorAll("button")]
    .find(item => item.innerText.replace(/\s+/g, "") === "登录");
  if (button) button.click();
  return !!button;
}

function pageWhere() {
  return { host: location.hostname, url: location.href };
}

function pageText() {
  return (document.body && document.body.innerText) || "";
}

const isHandedOff = space => space?.ownership === "agentDelegatedToUser";
const isUserOwned = space => space?.ownership === "user";
const isOurs = space => !isHandedOff(space) && !isUserOwned(space);

// 只挑一个能确定的标签页：本校或认证域名的标签唯一时用它；只有一个空白标签时用它；
// 其它情况一律不猜，交给调用方报 no_page。
function pickTab(tabs) {
  const campus = tabs.filter(tab => {
    try {
      return new URL(tab.url).hostname.endsWith("seu.edu.cn");
    } catch {
      return false;
    }
  });
  if (campus.length === 1) return campus[0];
  const blank = tabs.filter(tab => ["", "about:blank", "chrome:"].includes(tab.url));
  if (!campus.length && blank.length === 1) return blank[0];
  if (!campus.length && tabs.length === 1) return tabs[0];
  return null;
}

async function openPage(task) {
  const tabs = await task.tabs();
  const tab = pickTab(tabs ?? []);
  if (!tab) return null;
  return tab.label ? task.page(tab.label) : await task.adopt(tab.page);
}

// 把空间交回用户：交回之后这个空间不再由本次调用收掉，所以再报一次进度且 new_space 置 false。
async function handBack(task) {
  try {
    await task.handOff();
  } catch {
    // 交回失败也照样如实报告状态，不吞掉错误。
  }
  announce(task, false);
}

// 钥匙串凭据只在本机读取：security 的参数里只有条目名，口令只进内存。
// input.security 只为测试替换可执行文件，正式调用走 PATH 里的 security。
function readKeychain(service) {
  const security = input.security || "security";
  const read = args => childProcess.execFileSync(security, ["find-generic-password", "-s", service, ...args], {
    encoding: "utf8",
    stdio: ["ignore", "pipe", "pipe"],
  });
  let attributes;
  try {
    attributes = read([]);
  } catch (error) {
    if (error?.code === "ENOENT") return { state: "credential_unreadable", reason: "keychain_tool_missing" };
    return { state: "credential_missing" };
  }
  const account = /"acct"<blob>="([^"]*)"/.exec(attributes)?.[1] ?? "";
  let password;
  try {
    password = read(["-w"]).trim();
  } catch (error) {
    if (error?.code === "ENOENT") return { state: "credential_unreadable", reason: "keychain_tool_missing" };
    return { state: "credential_unreadable", reason: "password_unreadable" };
  }
  if (!account) return { state: "credential_unreadable", reason: "account_missing" };
  if (!password) return { state: "credential_unreadable", reason: "password_empty" };
  return { account, password };
}

// 登录空间：指定 --space 时必须是本命令自己的空间；新建或复用都只碰自己拥有的空间。
async function openLoginTask() {
  const spaces = await listTaskSpaces();
  const existing = input.space
    ? spaces.find(space => space.id === input.space)
    : spaces.find(space => space.name === spaceName);
  if (input.space && !existing) {
    return { state: "space_unavailable", reason: "space_missing", space: input.space };
  }
  if (existing && existing.name !== spaceName) {
    return { state: "space_unavailable", reason: "wrong_space", space: existing.id, name: existing.name };
  }
  if (existing && !isOurs(existing) && !input.resume) {
    // 已经交给用户的空间不能再抢：用户在登录中，抢走会打断他。
    return {
      state: isHandedOff(existing) ? "login_pending" : "resume_required",
      space: existing.id,
      hint: "用户完成登录后，用 --space " + existing.id + " --resume 继续。",
    };
  }
  const task = !existing ? await taskSpace(spaceName)
    : isHandedOff(existing) ? await takeOverTaskSpace(existing.id)
    : isUserOwned(existing) ? await claimTaskSpace(existing.id)
    : await taskSpace(existing.id);
  announce(task, !existing);
  return { task };
}

// 交给用户自己登录：不填任何字段，不提交任何表单。
async function interactiveOutcome(task, page) {
  try {
    await page.goto(loginUrl, { timeout: 15000 });
  } catch {
    // 跳转可能在中转页就返回，下面按最终落点判断。
  }
  const atLoginPage = await atLogin(page);
  const usable = await page.evaluate(loggedIn).catch(() => false);
  const where = await page.evaluate(pageWhere).catch(() => null);
  if (!atLoginPage && usable) return { state: "ok", space: task.spaceId, where };
  // 停在登录页，或者落点无法确认已登录：都把空间交回用户，不替他把表单填了。
  await handBack(task);
  return {
    state: "login_pending",
    space: task.spaceId,
    reason: atLoginPage ? "login_page" : "session_unverified",
    url: where?.url ?? loginUrl,
    hint: "请在 Ego Lite 里完成登录；之后用 --space " + task.spaceId + " --resume 继续。",
  };
}

// 钥匙串自动登录：只提交一次，口令错误不重试，出现验证码就停下把空间交回用户。
async function autoOutcome(task, page) {
  if (await page.evaluate(loggedIn).catch(() => false)) {
    // 已经有会话就不碰钥匙串：少一次系统授权，也不会多一次提交。
    return { state: "ok", space: task.spaceId, reused: true, where: await page.evaluate(pageWhere).catch(() => null) };
  }
  try {
    await page.goto(loginUrl, { timeout: 15000 });
  } catch {
    // 同上：按最终落点判断。
  }
  const formReady = await page.waitForSelector(accountSelector, { timeout: 12000 }).then(() => true, () => false);
  if (!formReady) {
    if (await page.evaluate(loggedIn).catch(() => false)) {
      return { state: "ok", space: task.spaceId, where: await page.evaluate(pageWhere).catch(() => null) };
    }
    await handBack(task);
    return { state: "login_failed", reason: "form_unavailable", space: task.spaceId };
  }
  // 验证码先看：出现验证码就完全不读凭据、不填表、不提交。
  if (await page.evaluate(captchaVisible, captchaSelector).catch(() => false)) {
    await handBack(task);
    return {
      state: "captcha_required",
      space: task.spaceId,
      hint: "统一认证要求验证码，自动登录已停下；请在 Ego Lite 里手动完成这次登录。",
    };
  }
  const credential = readKeychain(String(input.service ?? ""));
  if (credential.state) {
    await handBack(task);
    return {
      state: credential.state,
      reason: credential.reason,
      space: task.spaceId,
      hint: credential.state === "credential_missing"
        ? "钥匙串里没有这个条目：security add-generic-password -U -s " + input.service + " -a '一卡通号' -w"
        : "钥匙串条目读不出来，请在本机终端重新写入凭据。",
    };
  }
  secrets.push(credential.password);
  await page.fill(accountSelector, credential.account);
  await page.fill(passwordSelector, credential.password);
  // 只提交一次：口令错误绝不重试，避免触发风控。
  try {
    await page.click(submitSelector, { timeout: 8000 });
  } catch {
    await page.evaluate(clickSubmit).catch(() => false);
  }
  await page.waitForFunction(loggedIn, true, { timeout: 25000 }).catch(() => {});
  const ok = await page.evaluate(loggedIn).catch(() => false);
  const feedback = await page.evaluate(pageText).catch(() => "");
  if (ok) {
    return { state: "ok", space: task.spaceId, where: await page.evaluate(pageWhere).catch(() => null) };
  }
  // 失败前把口令从页面上抹掉，再把空间交回用户。
  await page.fill(passwordSelector, "").catch(() => {});
  await handBack(task);
  if (/用户名或密码错误|账号或密码错误|密码错误/.test(feedback)) {
    return {
      state: "bad_credentials",
      space: task.spaceId,
      hint: "统一认证返回口令错误；为避免触发风控不再重试。更新凭据：security add-generic-password -U -s "
        + input.service + " -a '一卡通号' -w",
    };
  }
  return { state: "login_failed", space: task.spaceId };
}

async function loginOutcome(action) {
  const opened = await openLoginTask();
  if (opened.state) return opened;
  const task = opened.task;
  try {
    const page = await openPage(task);
    if (!page) {
      await handBack(task);
      return { state: "no_page", space: task.spaceId, reason: "no_usable_tab" };
    }
    return action === "auto" ? await autoOutcome(task, page) : await interactiveOutcome(task, page);
  } catch (error) {
    await handBack(task);
    return { state: "login_error", space: task.spaceId, message: scrub(error) };
  }
}

// 只读检查：不新建空间、不接管空间、不提交表单，只在已有的本命令空间里读一次会话。
async function sessionOutcome() {
  const spaces = await listTaskSpaces();
  let target;
  if (input.space) {
    target = spaces.find(space => space.id === input.space) ?? null;
    if (!target) return { state: "space_unavailable", reason: "space_missing", space: input.space };
  } else {
    const ours = spaces.filter(space => String(space.name ?? "").startsWith(campusSpacePrefix));
    const usable = ours.filter(isOurs);
    if (usable.length) {
      target = usable[0];
    } else {
      // 没有自己拥有的空间时如实说明：要么已交给用户，要么归用户所有，要么根本没有。
      const waiting = ours.find(isHandedOff);
      if (waiting) {
        return { state: "login_pending", space: waiting.id, reason: "space_delegated", hint: "空间已交给用户，只读检查不接管它。" };
      }
      const owned = ours.find(isUserOwned);
      if (owned) {
        return { state: "space_user_owned", space: owned.id, hint: "空间归用户所有，只读检查不接管它。" };
      }
      return { state: "no_space", hint: "没有可复用的任务空间，先运行 seu-cli login。" };
    }
  }
  if (isHandedOff(target)) {
    return { state: "login_pending", space: target.id, reason: "space_delegated", hint: "空间已交给用户，只读检查不接管它。" };
  }
  if (isUserOwned(target)) {
    return { state: "space_user_owned", space: target.id, hint: "空间归用户所有，只读检查不接管它。" };
  }
  try {
    const task = await taskSpace(target.id);
    announce(task, false);
    const page = await openPage(task);
    if (!page) return { state: "no_page", space: task.spaceId, reason: "no_usable_tab" };
    try {
      await page.goto(probeUrl, { timeout: 14000 });
    } catch {
      // 跳转可能在中转页就返回，下面按最终落点判断。
    }
    const atLoginPage = await atLogin(page);
    const usable = await page.evaluate(loggedIn).catch(() => false);
    const where = await page.evaluate(pageWhere).catch(() => null);
    return {
      state: atLoginPage || !usable ? "login_required" : "ok",
      space: task.spaceId,
      name: target.name,
      where,
    };
  } catch (error) {
    return { state: "session_error", space: target.id, message: scrub(error) };
  }
}

// 收掉任务空间：指定 --space 时只收那一个；不带 --space 时只收本命令自己拥有的空间。
// 指定的空间也必须是 seu-cli 自己的校园空间：不是就拒绝，不去碰别人的空间。
async function logoutOutcome() {
  const spaces = await listTaskSpaces();
  let targets;
  if (input.space) {
    const target = spaces.find(space => space.id === input.space);
    if (!target) return { state: "space_unavailable", reason: "space_missing", space: input.space };
    if (!String(target.name ?? "").startsWith(campusSpacePrefix)) {
      return { state: "space_unavailable", reason: "foreign_space", space: target.id, name: target.name };
    }
    targets = [target];
  } else {
    targets = spaces.filter(space => isOurs(space) && String(space.name ?? "").startsWith(campusSpacePrefix));
  }
  if (!targets.length) return { state: "no_space", finished: [] };
  const finished = [];
  const failed = [];
  const refused = [];
  for (const space of targets) {
    if (isUserOwned(space) && !input.force) {
      refused.push(space.id);
      continue;
    }
    try {
      const task = isHandedOff(space) ? await takeOverTaskSpace(space.id)
        : isUserOwned(space) ? await claimTaskSpace(space.id)
        : await taskSpace(space.id);
      await task.finish({ keep: [] });
      finished.push(space.id);
    } catch (error) {
      failed.push({ space: space.id, message: scrub(error) });
    }
  }
  if (failed.length) return { state: "logout_error", finished, failed, refused };
  if (!finished.length) return { state: "space_user_owned", finished, refused, hint: "空间归用户所有，加 --force 才会收掉。" };
  return { state: "ok", finished, refused };
}

async function main() {
  const action = input.action || "login";
  if (action === "logout") return emit(await logoutOutcome());
  if (action === "session") return emit(await sessionOutcome());
  return emit(await loginOutcome(action));
}

const failureStates = { login: "login_error", auto: "login_error", session: "session_error", logout: "logout_error" };
try {
  await main();
} catch (error) {
  emit({ state: failureStates[input.action] ?? "login_error", message: scrub(error) });
}
