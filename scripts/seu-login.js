// seu-cli 自动登录脚本（供 ego-browser nodejs 执行）
// 输入：input.space（可选，已有任务空间编号）、input.name（新建空间名）、input.service（钥匙串条目名）
// 凭据从 macOS 钥匙串读取，口令不写入标准输出，也不进入命令行参数。

const cp = await import("node:child_process");

const emit = value => console.log("SEU_LOGIN_RESULT " + JSON.stringify(value));

function keychain(service) {
  let raw = "";
  try {
    raw = cp.execFileSync("security", ["find-generic-password", "-s", String(service)], { encoding: "utf8" });
  } catch (error) {
    return { state: "credential_missing" };
  }
  const account = raw.match(/"acct"<blob>="([^"]*)"/);
  let password = "";
  try {
    password = cp.execFileSync("security", ["find-generic-password", "-s", String(service), "-w"], { encoding: "utf8" }).trim();
  } catch (error) {
    return { state: "credential_unreadable" };
  }
  if (!account || !password) return { state: "credential_missing" };
  return { account: account[1], password };
}

const credential = keychain(input.service);
if (credential.state) {
  emit(credential);
  process.exit(0);
}

const loginUrl = "https://auth.seu.edu.cn/dist/#/dist/main/login?service=https%3A%2F%2Fi.seu.edu.cn%2Flogin";

const lookups = await listTaskSpaces();
const entry = input.space
  ? lookups.find(space => space.id === input.space)
  : lookups.find(space => space.name === input.name);

let task;
if (!entry) {
  task = await taskSpace(input.name);
} else if (entry.ownership === "agentDelegatedToUser") {
  task = await takeOverTaskSpace(entry.id);
} else if (entry.ownership === "user") {
  task = await claimTaskSpace(entry.id);
} else {
  task = await taskSpace(entry.id);
}

const tabs = await task.tabs();
if (!tabs.length) {
  emit({ state: "no_page", space: task.spaceId });
  await task.handOff();
  process.exit(0);
}
const page = task.page(tabs[0].label);

const loggedIn = () => {
  const blocked = ["auth.seu.edu.cn", "newids.seu.edu.cn", "ids.seu.edu.cn", "vpn.seu.edu.cn"];
  if (blocked.includes(location.hostname)) return false;
  if (location.hostname !== "seu.edu.cn" && !location.hostname.endsWith(".seu.edu.cn")) return false;
  return !document.querySelector('input[type="password"]');
};

try {
  const ready = await page.evaluate(loggedIn).catch(() => false);
  if (!ready) {
    await page.goto(loginUrl, { timeout: 15000 }).catch(() => {});
    await page.waitForSelector('input[placeholder="一卡通号/唯一ID"]', { timeout: 12000 });
    await page.fill('input[placeholder="一卡通号/唯一ID"]', credential.account);
    await page.fill('input[placeholder="请输入密码"]', credential.password);

    const captcha = await page.evaluate(() => {
      const field = document.querySelector('input[placeholder="请输入验证码"]');
      return !!field && field.getClientRects().length > 0;
    });
    if (captcha) {
      emit({ state: "captcha_required", space: task.spaceId });
      await task.handOff();
      process.exit(0);
    }

    try {
      await page.click('button:has-text("登 录")', { timeout: 8000 });
    } catch (error) {
      await page.evaluate(() => {
        const button = [...document.querySelectorAll("button")].find(item => item.innerText.replace(/\s+/g, "") === "登录");
        if (button) button.click();
      });
    }
    await page.waitForFunction(loggedIn, true, { timeout: 25000 }).catch(() => {});
  }

  const ok = await page.evaluate(loggedIn).catch(() => false);
  const feedback = await page.evaluate(() => (document.body && document.body.innerText) || "").catch(() => "");
  const badCredential = /用户名或密码错误|账号或密码错误|密码错误/.test(feedback);
  emit({
    state: ok ? "ok" : badCredential ? "bad_credentials" : "login_failed",
    space: task.spaceId,
    host: await page.evaluate(() => location.hostname).catch(() => null),
  });
  if (!ok) await task.handOff();
} catch (error) {
  emit({ state: "login_error", space: task.spaceId, message: String(error).slice(0, 200) });
  await task.handOff();
}
