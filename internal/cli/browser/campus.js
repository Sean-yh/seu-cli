
const emit = value => console.log("SEU_CLI_RESULT " + JSON.stringify(value));
const authHosts = ["auth.seu.edu.cn", "newids.seu.edu.cn", "ids.seu.edu.cn"];
// 单点登录自动跳转最长等这么久；途中地址一直在变就继续等。
const signOnTimeout = 15000;
// 认证页或带 ticket 的落地页上，地址连续这么久没再变，才认定它停住了。
const signOnSettle = 3000;
const signOnPoll = 100;

// 任务空间一拿到就报给 Go 侧：进程被超时杀掉时，只有本次新建的空间才会被收掉，
// 用户自己的空间保持原样。
function announce(task, newSpace) {
  console.log("SEU_CLI_PROGRESS " + JSON.stringify({ space: task.spaceId, new_space: !!newSpace }));
}

async function lookupTask(name, missingState) {
  const spaces = await listTaskSpaces();
  const current = input.space
    ? spaces.find(space => space.id === input.space)
    : spaces.find(space => space.name === name);
  if ((input.space && !current) || (current && current.name !== name)) {
    emit({ state: missingState, space: input.space });
    return null;
  }
  const handedOff = current?.ownership === "agentDelegatedToUser";
  const userOwned = current?.ownership === "user";
  if ((handedOff || userOwned) && !input.resume) {
    emit({ state: handedOff ? "login_pending" : "resume_required", space: current.id });
    return null;
  }
  const task = !current ? await taskSpace(name)
    : handedOff ? await takeOverTaskSpace(current.id)
    : userOwned ? await claimTaskSpace(current.id)
    : await taskSpace(current.id);
  announce(task, !current);
  return { task, newSpace: !current };
}

// 认证域名上出现可见输入框，或本校页面上出现可见密码框，才是等用户操作的登录页。
// 统一认证会话仍有效时，子站的首次访问会自己走完「认证页 → 带 ticket 的落地页 → 目标页」，
// 途中认证页没有任何可见输入框；这段路程记为 passing，不算需要登录。
// 隐藏域（CSRF 之类）不算输入框：认证页上有没有隐藏 input 不能用来判断需不需要登录。
// loaded 表示文档已经加载完；没加载完的认证页还在准备跳转，不能当作停住。
// 函数体自包含（Ego page.evaluate 不传闭包）。
function signOnView(hosts) {
  const inputs = [...document.querySelectorAll('input:not([type="hidden"])')]
    .filter(input => input.getClientRects().length > 0);
  const href = location.href;
  const loaded = document.readyState === "complete";
  if (hosts.includes(location.hostname)) return { login: true, passing: inputs.length === 0, href, loaded };
  if (location.hostname.endsWith(".seu.edu.cn") && inputs.some(input => input.type === "password")) {
    return { login: true, passing: false, href, loaded };
  }
  const ticket = new URLSearchParams(location.search).has("ticket") || /ticket=/.test(location.hash);
  return { login: false, passing: ticket, href, loaded };
}

// 等单点登录的自动跳转走完再下结论：只有停在登录页不动才是真的需要登录。
// 地址还在变、或文档还没加载完，就继续等（慢网下跳转可能超过几秒）；
// 地址连续 signOnSettle 没变才算停住。不在跳转途中时只读一次就返回。
async function atLogin(page, timeout = signOnTimeout) {
  const deadline = Date.now() + timeout;
  let passing = false;
  let href = null;
  let stillSince = Date.now();
  for (;;) {
    const view = await page.evaluate(signOnView, authHosts).catch(() => null);
    // 跳转途中文档会短暂读不到；从没见过跳转时读不到就按原样当作不在登录页。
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

async function open(page, url) {
  // A normal single sign-on redirect can replace the current document.
  try { await page.goto(url, { timeout: 14000 }); } catch {}
  // goto 可能在认证中转页上就返回：等跳转走完，调用方读到的才是最终落点。
  // 返回值就是「是否停在需要用户操作的登录页」，调用方不必再等一遍。
  return await atLogin(page);
}

async function openCampusCard(task, portal) {
  const portalIsReady = acceptLogin => {
    if (acceptLogin && document.querySelector('input[type="password"]')) return true;
    if (location.origin !== "https://i.seu.edu.cn") return null;
    const frames = [...document.querySelectorAll("iframe")].map(frame => frame.contentDocument).filter(Boolean);
    const lists = [document, ...frames].map(doc => [...doc.querySelectorAll(".favoriteapp-center .we-tooltip.item")])
      .filter(tiles => tiles.length);
    if (lists.length !== 1) return null;
    const matches = lists[0].flatMap((tile, index) =>
      tile.getClientRects().length && tile.textContent.trim() === "校园卡" ? [index] : []);
    return matches.length === 1 ? { index: matches[0] } : null;
  };
  if (!(await portal.evaluate(portalIsReady, false).catch(() => false))) {
    await open(portal, "https://i.seu.edu.cn/");
    await portal.waitForFunction(portalIsReady, true, { timeout: 12000 }).catch(() => {});
  }
  if (await atLogin(portal)) return { state: "login_required" };
  const position = await portal.evaluate(portalIsReady, false);
  if (!position) return { state: "card_entry_unavailable" };
  const tile = "css=.favoriteapp-center .we-tooltip.item >> nth=" + position.index;
  const popup = portal.waitForEvent("popup", { timeout: 10000 }).catch(() => null);
  const receipt = await portal.click(tile, { label: "打开信息门户校园卡" });
  const page = receipt.popups?.[0] ? task.page(receipt.popups[0].label) : await popup ?? portal;
  const cardIsReady = acceptLogin => (acceptLogin && !!document.querySelector('input[type="password"]'))
    || (location.origin === "https://vcard-app.seu.edu.cn"
      && location.pathname === "/campus-card-pc/campusCard"
      && /账户余额\s*[：:]\s*[￥¥]/.test(document.body?.innerText ?? ""));
  await page.waitForFunction(cardIsReady, true, { timeout: 12000 }).catch(() => {});
  if (await atLogin(page)) return { state: "login_required" };
  return await page.evaluate(cardIsReady, false).catch(() => false)
    ? { state: "ok", page }
    : { state: "unavailable" };
}
