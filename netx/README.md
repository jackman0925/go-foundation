# netx

`netx` 提供 URL、HTTP 和本机网络接口相关的小工具。

## 导入

```go
import "github.com/jackman0925/go-foundation/netx"
```

## 基础用法

```go
domain, err := netx.Domain("https://example.com:8443/a/b?x=1")
joined, err := netx.URLPathJoin("https://example.com/api/", "/v1/", "users?active=true")
clientIP := netx.ClientIPFromHTTPRequest(request)
err := netx.ShutdownHTTPServer(shutdownCtx, server)
interfaces, err := netx.LocalIPv4Interfaces(netx.LocalInterfaceOptions{})
ips := netx.LocalIPsFromInterfaces(interfaces, bindAddr, showAll)
subnets := netx.InterfacesBySubnet(interfaces, bindAddr, showAll)
```

## 注意事项

### 查询有线或 Wi-Fi 接口

```go
interfaces, err := net.Interfaces()
if err != nil {
	return err
}
for _, iface := range interfaces {
	kind, err := netx.DetectInterfaceKind(iface.Name)
	if err != nil {
		// TODO: 记录查询错误；仍可展示该接口已有的地址，不要因识别失败过滤地址。
		continue
	}
	switch kind {
	case netx.InterfaceWiFi:
		// TODO: 显示 Wi-Fi 标识。
	case netx.InterfaceEthernet:
		// TODO: 显示以太网标识。
	default:
		// TODO: 显示类型未知。
	}
}
```

示例需导入标准库 `net` 和本库 `netx`。本接口独立于 IPv4 筛选，不改变 NetworkInterface 结构或 LocalIPv4Interfaces 的行为。

- Windows 使用 GetIfEntry2Ex 查询类型及 HardwareInterface/FilterInterface 标志；虚拟接口不追溯底层连接方式。
- Linux 使用 sysfs 的设备关联、wireless/phy80211 标记及接口类型；无设备关联或不支持的设备总线返回 unknown。
- macOS 使用 SystemConfiguration 原生接口，需要 CGO 和系统 SDK；CGO_ENABLED=0 时仍可编译，但类型查询返回 unknown。
- 其他平台返回 unknown。网卡不存在或系统查询失败返回 unknown 和 error；未确认类型返回 unknown、nil。
- 不根据网卡名称或私有 IP 猜测类型；网卡改名不影响类型判断。
- ethernet/wifi 仅表示操作系统报告的信息，不代表已连接、能上网或访问某个目标实际使用该网卡。
- 虚拟机内模拟网卡可能被系统报告为硬件以太网；不承诺识别宿主机的实际物理链路，unknown 也不能解释为“不是 Wi-Fi”。

系统接口依据：[Windows MIB_IF_ROW2](https://learn.microsoft.com/en-us/windows/win32/api/netioapi/ns-netioapi-mib_if_row2)、[Apple 网络接口类型](https://developer.apple.com/documentation/systemconfiguration/network-interface-types)。

### 收集 LAN 地址候选

Windows 的 `vEthernet` 可能承载实际可用的局域网地址。需要展示完整候选时使用已有选项：

```go
interfaces, err := netx.LocalIPv4Interfaces(netx.LocalInterfaceOptions{
	IncludeVirtual: true,
})
if err != nil {
	return err
}
for _, iface := range interfaces {
	if netx.IsVirtualInterfaceName(iface.Name) {
		// TODO: 展示为其他候选地址，提示需要确认；不要直接丢弃。
		continue
	}
	// TODO: 展示普通候选地址，同样需要客户端验证连通性。
}
```

此选项不会放开回环、未启用接口和 RFC2544 地址的默认过滤。应始终允许查看其他候选，不能仅在普通候选为空时才收集。

名称匹配与私有 IP 地址段都不能证明可达性；实际访问还取决于服务监听地址、防火墙和网络路径。`localhost` 回退只是展示行为，不表示机器没有 LAN 地址。

### 其他约定

- `Domain` 返回 `scheme://host[:port]`；
- `URLPathJoin` 保留第一个非空 scheme 和 host，并使用最后一个非空 query；
- `ClientIPFromHTTPRequest` 只解析 `RemoteAddr`，不信任代理头，避免在公共库中隐式接受可伪造来源。
- `ShutdownHTTPServer` 会先等待在途 HTTP 请求完成；上下文超时或取消后会关闭活动连接。被 Hijack 的连接（例如 WebSocket）需要业务项目自行关闭。
- `LocalIPv4Interfaces` 默认跳过 loopback、inactive、常见虚拟/隧道接口和 RFC2544 benchmark 地址。
