# 38: 更新检查只通知

**What to build:** 兑现 spec.md:173：更新只通知，不自动下载或安装。

**Blocked by:** 无

**Status:** ready-for-agent

- [ ] 仅在用户显式执行"检查更新"时联网，启动、打开项目、Git 操作均不触发
- [ ] 检查结果只显示当前版本、最新版本与发布页链接；打开链接走系统浏览器，不下载、不安装、不自替换
- [ ] 无更新/网络失败/源未配置时给轻量通知，不阻塞 UI、不写遥测
- [ ] 请求带超时与可取消；不复用 Git 凭据，不保存任何令牌
- [ ] 测试覆盖成功、无更新、HTTP 错误、超时、源未配置；真实网络只做手动冒烟
- [ ] README 与 release-status 说明"只通知"

更新源：GitHub 公开仓库 https://github.com/ByteTrue/bygit，releases API 为 https://api.github.com/repos/ByteTrue/bygit/releases/latest。构建期可由变量覆盖；未配置时命令提示"未配置更新源"。
