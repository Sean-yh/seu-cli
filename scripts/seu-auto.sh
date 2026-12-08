#!/bin/bash
# seu-cli 自动续期包装器：会话过期时用钥匙串里的账号自动登录，再继续原命令。
# 用法：
#   ./seu-auto.sh balance            # 等同于 seu-cli balance，掉线时自动登录后重试
#   ./seu-auto.sh spending --days 3
#   ./seu-auto.sh login              # 只做一次自动登录

set -uo pipefail

CLI="${SEU_CLI:-/opt/homebrew/bin/seu-cli}"
EGO="${EGO_BROWSER:-$HOME/.local/bin/ego-browser}"
SERVICE="${SEU_KEYCHAIN_SERVICE:-seu-sso}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LOGIN_JS="$SCRIPT_DIR/seu-login.js"

if [ ! -x "$CLI" ]; then
  echo "找不到 seu-cli：$CLI" >&2
  exit 1
fi

run_login() {
  local space="${1:-}"
  local space_arg="null"
  [ -n "$space" ] && space_arg="$space"
  { printf 'const input = {"space": %s, "name": "东南大学自动登录", "service": "%s"};\n' "$space_arg" "$SERVICE"; cat "$LOGIN_JS"; } | "$EGO" nodejs 2>&1 | sed -n 's/^SEU_LOGIN_RESULT //p' | tail -1
}

keychain_tip() {
  echo "钥匙串里没有账号凭据。先在本机终端执行（-w 放最后，会隐藏提示你输入密码，密码不经过对话）：" >&2
  echo "  security add-generic-password -U -s $SERVICE -a '你的学号' -w" >&2
}

if [ "${1:-}" = "login" ]; then
  result="$(run_login)"
  echo "$result"
  case "$result" in
    *credential_missing*) keychain_tip ;;
  esac
  exit 0
fi

out="$("$CLI" "$@" 2>&1)"
code=$?

if printf '%s' "$out" | grep -q -E '"state": *"(login_required|login_pending|resume_required)"'; then
  space="$(printf '%s' "$out" | sed -n 's/.*"space": *\([0-9]\{1,\}\).*/\1/p' | head -1)"
  echo "会话已过期，正在用钥匙串凭据自动登录…" >&2
  login_result="$(run_login "${space:-}")"
  echo "$login_result" >&2
  case "$login_result" in
    *"\"state\":\"ok\""*|*"\"state\": \"ok\""*)
      if [ -n "$space" ]; then
        exec "$CLI" "$@" --space "$space" --resume
      else
        exec "$CLI" "$@"
      fi
      ;;
    *credential_missing*)
      keychain_tip
      printf '%s\n' "$out"
      exit 1
      ;;
    *captcha_required*)
      echo "门户要求输入验证码，自动登录停下，请在 ego-lite 里手动完成这次登录。" >&2
      printf '%s\n' "$out"
      exit 1
      ;;
    *bad_credentials*)
      echo "门户返回「用户名或密码错误」：钥匙串里的账号或密码不对。为避免触发风控，脚本不再重试。" >&2
      echo "更新凭据：security add-generic-password -U -s $SERVICE -a '你的学号' -w" >&2
      printf '%s\n' "$out"
      exit 1
      ;;
    *)
      echo "自动登录未成功，原结果如下。" >&2
      printf '%s\n' "$out"
      exit 1
      ;;
  esac
fi

printf '%s\n' "$out"
exit "$code"
