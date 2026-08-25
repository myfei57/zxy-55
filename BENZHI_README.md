基于 Go 实现的 StageCtl 项目，一款后端服务，负责剧场舞台机械与灯光的联动控制、场景指令落盘与安全联锁审计。

StageCtl 提供舞台设备状态、吊杆防碰撞与过载保护、升降台检修锁定、灯光预置与渐变、
场景指令序列、安全联锁与急停、移动台车区段定位、运行配额与操作审计的 JSON API 控制台。

## 构建与运行

```bash
go build -mod=vendor ./...
go test -mod=vendor -count=1 ./...
go vet -mod=vendor ./...
./bin/stagectl
```

默认监听 :8080，数据目录为 data/，可用环境变量 STAGECTL_ADDR 与 STAGECTL_DATA 覆盖。
