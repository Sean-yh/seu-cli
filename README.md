# seu-cli

面向 macOS 的东南大学校园服务命令行工具。支持查询网费与校园卡余额、统计校园卡消费、查看数智东南工作台应用，以及准备总务报修草稿。命令以 JSON 输出，适合脚本和 Agent 调用。

## 安装

用 uv 在 macOS 安装。uv 会创建独立的 Python 环境，并安装 `seu-cli` 和 `seu-campus` 两条命令。[安装 uv](https://docs.astral.sh/uv/getting-started/installation/)

```bash
uv tool install git+https://github.com/xiaoan17/seu-cli.git
seu-cli --version
```

首次安装时，若 uv 提示命令目录尚未加入 `PATH`，运行 `uv tool update-shell` 后打开新终端。

用 `uv tool upgrade seu-cli` 升级，用 `uv tool uninstall seu-cli` 卸载。旧版通过复制文件安装的用户可先移动原有的两个命令作为备份，再交给 uv 管理。

余额、账单和在线报修表单使用 Ego Lite 的 `ego-browser`。实时工作台读取需要数智东南客户端、Swift 和 macOS 辅助功能权限。

## 使用

| 命令 | 用途 |
| --- | --- |
| `seu-cli schema` | 列出命令及其登录要求和操作影响 |
| `seu-cli schema spending` | 以 JSON 查看参数、类型、默认值及用法 |
| `seu-cli services` | 列出已经接入的服务和命令 |
| `seu-cli services --live` | 读取数智东南当前工作台，打开「全部应用」可查看完整目录 |
| `seu-cli services 校园卡` | 查看校园卡的入口和可用命令 |
| `seu-cli balance` | 查询网费与校园卡余额 |
| `seu-cli balance network` | 只查询网费余额 |
| `seu-cli spending --days 7` | 查询校园卡逐笔流水，按天和商户汇总 |
| `seu-cli repair schema` | 查看报修表单字段 |
| `seu-cli repair open` | 在浏览器打开报修表单 |
| `seu-cli repair prepare --help` | 查看填写报修草稿所需的参数 |

消费统计按上海时间计算自然日，默认包含当天及之前六天。餐饮支出按账单中的商户名称识别。

浏览器命令复用已有的校园登录会话。返回 `login_required` 时，可在打开的浏览器空间完成登录，再用原命令加 `--space` 和 `--resume` 继续。空间编号取自结果的 `space` 字段。

## 命令约定

业务命令向标准输出写入一个 JSON 对象。调用方先看退出码，`0` 表示当前命令成功，`1` 表示业务操作失败或未完成。参数解析失败时退出码为 `2`，诊断写入标准错误。结果中的 `state` 可提供更具体的状态，例如 `login_required`。

用 `seu-cli schema repair prepare` 查看报修填写的参数和影响。用 `seu-cli repair draft` 预览报修内容，再调用 `repair prepare` 填写在线表单。

## 维护

`seu_cli/cli.py` 处理命令和浏览器流程，随包分发的 `campus.swift` 读取数智东南的客户端状态和当前工作台。每轮扩展一个可验证的用户场景，同时补充帮助、参数查询和使用示例。

```bash
uv tool install .
seu-cli schema spending
python3 -m unittest discover -s tests
```

个人账单、报修附件和浏览器诊断文件可保存在 Git 忽略的 `exports/` 或 `local/` 内。提交样例时使用虚构数据。
