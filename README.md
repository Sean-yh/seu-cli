# seu-cli

面向 macOS 的东南大学校园服务命令行工具。支持查询网费与校园卡余额、统计校园卡消费、查看数智东南工作台应用，以及准备总务报修草稿。命令以 JSON 输出，适合脚本和 Agent 调用。

## 安装

本地需要 Python 3.9 或更新版本。余额、账单和在线报修表单使用 Ego Lite 提供的 `ego-browser`。实时读取工作台需要已安装的数智东南客户端、Swift 和 macOS 辅助功能权限。

```bash
mkdir -p "$HOME/.local/bin"
install -m 0755 bin/seu-cli bin/seu-campus "$HOME/.local/bin/"
```

将 `$HOME/.local/bin` 加入 `PATH` 后可直接运行命令。

## 使用

| 命令 | 用途 |
| --- | --- |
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

## 维护

`bin/seu-cli` 处理命令和浏览器流程。`bin/seu-campus` 通过 macOS 辅助功能读取数智东南的客户端状态和当前工作台。运行下列命令可检查本地安装。

```bash
bin/seu-cli --help
bin/seu-cli repair schema
bin/seu-campus status
```

个人账单、报修附件和浏览器诊断文件可保存在 Git 忽略的 `exports/` 或 `local/` 内。提交样例时使用虚构数据。
