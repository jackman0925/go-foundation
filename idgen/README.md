# idgen

`idgen` 提供可配置的 Snowflake ID 生成器，以及适合低并发场景的前端安全数字 ID 生成器。

## 导入

```go
import "github.com/jackman0925/go-foundation/idgen"
```

## Snowflake 基础用法

```go
generator, err := idgen.NewSnowflake(idgen.SnowflakeOptions{
    MachineID: 1,
})
if err != nil {
    return err
}

id, err := generator.NextID()
```

## Snowflake 十六进制字符串

```go
text, err := generator.NextHex()
if err != nil {
    return err
}
// TODO: 将 text 作为 JSON 字符串字段返回前端。
```

NextHex 与 NextID 使用同一个生成器状态，每次调用都会生成新的 ID，而非返回上次 ID 的另一种表示。
输出为小写十六进制，无 0x 前缀、不补零；有效的非负 int64 ID 最多 16 个字符。
字符串长度不固定，不保证字符串字典序与 ID 数值顺序一致。
前端始终保留为字符串，不调用 Number 或 parseInt，避免精度丢失。

编码不会改善底层唯一性：MachineID 必须唯一，同一节点必须长期复用生成器，
并由调用方保证重启不会重用已发放的时间与序号。时间需处于 Epoch 起算的有效雪花时间范围内。

## SafeNumberID 使用示例

`SafeNumberID` 生成纯数字 ID，默认 14 位，数值小于 JavaScript `Number.MAX_SAFE_INTEGER`，前端用 `number` 接收也不会丢失精度。

```go
generator, err := idgen.NewSafeNumberID(idgen.SafeNumberIDOptions{})
if err != nil {
    return err
}

id, err := generator.Next()
text, err := generator.NextString()
```

默认格式为：

```text
YYDDDHHMMSS + SSS
```

示例：`26224090807000` 表示 2026 年第 224 天 09:08:07，同秒内序列为 `000`。

可按低并发容量调整同秒序列位数：

```go
generator, err := idgen.NewSafeNumberID(idgen.SafeNumberIDOptions{
    SequenceDigits: 4,
})
```

`SequenceDigits` 可设置为 `1` 到 `4`。默认 `3` 表示同一实例同一秒最多生成 `1000` 个 ID；最大 `4` 表示最多 `10000` 个，仍保持 JS 安全整数范围内。

## 老项目 Snowflake 适配示例

老项目如果原来习惯直接调用 `utils.GenerateID()`，建议在业务项目中新增一个很薄的适配包。全局实例放在业务项目里，`go-foundation` 不内置全局生成器，避免隐藏 `MachineID` 配置。

```go
package id

import (
    "errors"

    "github.com/jackman0925/go-foundation/idgen"
)

var generator *idgen.Snowflake

func Init(machineID int64) error {
    g, err := idgen.NewSnowflake(idgen.SnowflakeOptions{
        MachineID: machineID,
    })
    if err != nil {
        return err
    }
    generator = g
    return nil
}

func NextID() (int64, error) {
    if generator == nil {
        return 0, errors.New("id generator is not initialized")
    }
    return generator.NextID()
}
```

启动阶段从配置传入 `MachineID`：

```go
if err := id.Init(cfg.App.MachineID); err != nil {
    return err
}
```

业务代码中调用：

```go
orderID, err := id.NextID()
```

## 注意事项

- `MachineID` 必须在 `0` 到 `1023` 之间；
- Snowflake 生成器使用实例状态，不使用全局机器号，避免不同项目隐式互相影响；
- 如果系统时钟回拨，Snowflake 的 `NextID` 会返回错误，调用方应显式处理；
- `SafeNumberID` 必须长期复用同一实例；不要每次发号都创建新实例。Safe 指 JS 数字精度安全，不代表全局唯一；
- 默认时区为 UTC（此前默认本地时区，这是行为变化）；显式 Location 仍受支持，推荐固定时区，避免夏令时；
- 时间前缀回退时返回 `ErrSafeNumberIDClockRollback`，可通过 errors.Is 判断；不会重置序号，恢复到上次时间时继续原序号，超过上次时间才重新计数；
- 两位年份从 99 到 00 时同样拒绝发号；不承诺跨世纪唯一性；
- 多实例同配置同秒生成、重启后同秒生成均可能重复；回拨检测仅保护当前实例的内存状态，不能跨进程重启；
- 持久化 ID 应设置数据库唯一约束；多进程或跨重启唯一性需要额外的节点划分或持久状态；
- `SafeNumberID` 同一秒序列耗尽时会返回错误，不会隐藏等待；
- 核心业务 ID、跨服务唯一 ID 仍建议使用 Snowflake，并在面向前端的 API 中按字符串返回。
