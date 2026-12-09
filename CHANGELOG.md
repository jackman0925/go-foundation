# Changelog

本文档记录 go-foundation Lib的所有重要变更。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)，
版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

---

## [Unreleased]

## [0.2.9] - 2026-12-09

- 新增 `moneyx`，提供整数分金额格式化、千分位和人民币中文大写，使用整数运算并覆盖 int64 边界。
- 新增 `netx.DetectInterfaceKind`，独立查询系统报告的 ethernet/wifi/unknown 类型；Windows、Linux、macOS 分平台实现，macOS 关闭 CGO 时降级为 unknown，不改变现有地址筛选。

## [0.2.8] - 2026-11-28

- 新增 `Snowflake.NextHex`，复用雪花生成器状态，返回可作为 JS 字符串使用的小写十六进制 ID。

- SafeNumberID 增加时间前缀回拨检测并保留序号高水位；默认时区从本地时区改为 UTC，显式 Location 配置保持支持。
- 补充回拨恢复、序号耗尽和跨年测试，明确多实例、重启及两位年份的唯一性限制。

## [0.2.7] - 2026-11-23

- 修复 Windows 受限根目录写入句柄缺少读取文件属性权限，导致 `filex.CopyAtomicAt` 在 `Chmod` 阶段以 `Access is denied` 失败的问题；补充创建与覆盖测试。
- 修复 Windows 下 `pathx.Root.OpenDir("")` 使用无效的 `"."` 相对对象名，导致工作目录根路径无法读取的问题；补充根目录枚举回归测试。
- Windows `pathx.Root` 将 NT 的对象不存在、名称冲突和访问被拒绝状态映射为 Go 标准错误，保证文件不存在、重名上传和权限处理可跨平台复用。

## [0.2.5] - 2026-11-22

- 修复 Windows 下 `pathx.OpenRoot` 将盘符设备映射误判为 reparse point、导致正常工作目录无法打开的问题；仍会拒绝工作目录及其内部的 junction、符号链接等 reparse point。
- `pathx.Root` 新增 `OpenDir`，支持在受限目录句柄下安全枚举根目录或内部目录，避免文件列表回退到不安全的字符串路径访问。
- `filex` 新增 `WriteAtomicAt` 与 `CopyAtomicAt`，在 `pathx.Root` 约束的相对路径内完成临时文件写入、同步与原子替换。
- `CopyAtomicAt` 可按选项创建父目录，并拒绝符号链接或 Windows reparse point 导致的根目录逃逸；补充正常写入与逃逸拒绝测试。

## [0.2.1] - 2026-11-13

- 新增 `pathx.ResolveRealUnderRoot`，解析已存在目标的符号链接并拒绝最终真实路径越界；明确不提供并发文件访问隔离。
- 新增 `pathx.Root` 受限根目录文件操作：通过目录句柄执行打开、创建、建目录、删除和重命名，防御符号链接、Windows reparse point 及目录替换带来的路径逃逸。
- `pathx.Root` 在 macOS/Linux 使用 `openat` 与 `O_NOFOLLOW`，Windows 使用 `NtCreateFile` 的 `RootDirectory` 与 `OBJ_DONT_REPARSE`；补充文件生命周期、链接逃逸、根路径替换和并发安全测试。

## [0.1.9] - 2026-11-12

- 新增 `filex.WriteAtomic/CopyAtomic`，提供同目录临时文件写入与重命名提交，明确非 Unix 平台与持久性限制。
- 新增 `pathx` 路径原语，严格一次 URL 解码、跨平台危险路径校验及根目录词法解析；不提供符号链接隔离。

## [0.1.8] - 2026-11-11

- 新增 `filex.FormatDecimalSize` 与 `FormatBinarySize`，统一文件大小展示，支持完整 int64 范围并提供跨语言测试样例。

## [0.1.7] - 2026-11-04

- 新增 `xmlx`，支持结构体与 XML 字符串互转及缩进输出，补充属性、嵌套列表、命名空间和错误边界测试。

- 明确 `netx` 网卡名称判断与网络可达性的边界，补充 Windows vEthernet 候选收集示例及回归测试，保持默认过滤行为不变。

## [0.1.6] - 2026-09-07

- 新增 `netx.ShutdownHTTPServer`，优先优雅关闭 HTTP 服务；超时或取消后强制关闭活动连接，避免进程退出被在途请求阻塞。

## [0.1.5] - 2026-08-26

- 新增 `lockx` 包，提供仅在单个进程内生效的按键互斥锁。
- 支持 `Lock` 上下文取消、`TryLock` 非阻塞获取和幂等解锁。
- 同一键等待者按队列逐个唤醒，取消的等待者会被清理；无等待者时自动清理锁键状态。
- 明确不提供分布式锁、重入、自动续期和全局默认实例，保持基础库边界清晰。
- 补充锁竞争、取消等待、重复解锁、不同键并行和状态清理等单元测试。

## [0.1.4] - 2026-08-18

- 增强 `timex` 包，新增斜杠、紧凑日期和短年份日期时间格式常量。
- `timex.ParseTime` 支持 `2006/01/02 15:04:05`、`20060102150405`、`2006/01/02`、`20060102` 等常见格式。
- 新增 `ParseTimeInLocation`、Unix 毫秒时间戳转换、日期加减、日期比较、秒数差值和年龄计算工具。
- 新增周边界计算、中文星期、ISO 星期数字和毫秒级日期时间格式化工具。
- 补充 `timex` 单元测试，覆盖时区保留、格式解析、日期比较、年龄边界、星期转换和周边界。

## [0.1.3] - 2026-08-15

- 新增 `mailx` 包，提供基础 SMTP 邮件发送能力。
- 支持 `To`、`Cc`、`Bcc` 多收件人场景，`Bcc` 只参与 SMTP 投递，不写入 MIME 邮件头。
- 支持纯文本、HTML、文本加 HTML 混合正文和附件发送。
- 新增 `mailx.Sender` 接口，便于业务项目替换实现或单元测试 mock。
- 新增 `mailx.LimitedSender`，支持对邮件发送进行实例级并发限制和等待队列限制。
- 新增 `mailx.ErrMailBusy`，当并发和等待队列都满时明确返回错误，邮件不会静默丢弃。
- 新增 `mailx.NewSMTPClient`，提供默认带限流保护的 SMTP 推荐入口。
- SMTP 发送支持超时、最大邮件大小限制、明文、STARTTLS 和隐式 TLS 连接方式。
- 补充 `mailx` 单元测试和本地假 SMTP 服务测试，覆盖 MIME 构建、收件人去重、密送保护、并发限制、等待队列满和 SMTP 投递流程。

## [0.1.2] - 2026-08-12

- 新增 `idgen.SafeNumberID`，提供前端 JS 安全的本地数字 ID 生成器。
- 支持 `SafeNumberID.Next()` 返回 `int64`，以及 `SafeNumberID.NextString()` 返回数字字符串。
- `SafeNumberID` 支持可配置同秒序列位数，默认 3 位，最大 4 位，保持在 JavaScript 安全整数范围内。
- 补充 `SafeNumberID` 单元测试，覆盖格式、并发唯一性、序列溢出和 JS 安全整数边界。
- 更新 `idgen` 文档，明确 `SafeNumberID` 只保证同一生成器实例内不重复，不替代跨机器全局唯一 ID。

## [0.1.1] - 2026-07-10

- 新增 `filex`，提供文件存在性、文本读写、文件复制、大小和路径信息工具。
- 优化 `netx` 本机网卡筛选，补充 Windows 下 VMware、VirtualBox、Hyper-V、vEthernet 等虚拟网卡名称识别。

## [0.1.0] - 2026-07-08

- 初始化 `go-foundation` module。
- 新增 `config`、`errors`、`response`、`pagination`、`timex`、`stringx`、`jsonx`、`crypto`、`idgen` 包。
- default tag、命名转换、密码哈希、map checksum、Snowflake ID 生成器。
- 16 位 MD5、总页数计算、字符串校验、版本比较、URL 处理、HTTP 客户端 IP 提取、本机 IPv4 网卡筛选。
- AES 加解密、gzip/zlib、CRC16、slice helpers、颜色转换、经纬度距离计算。
- 新增各包单元测试和基础示例。
