# Light NAS MVP

一个不依赖 Docker 的轻量本地文件网关原型。

## 启动

```bash
go run ./server
```

默认：

- 地址：http://127.0.0.1:8080
- 首次打开网页时创建管理员账号
- 默认建议存储目录：`./storage`
- 默认配置文件：`./lightnas-config.json`
- 默认审计日志：`./lightnas-config-audit.log`

## 配置

```bash
LIGHTNAS_ROOT=/path/to/files LIGHTNAS_ADDR=:8080 LIGHTNAS_CONFIG=/path/to/lightnas-config.json go run ./server
```

`LIGHTNAS_ROOT` 和 `LIGHTNAS_ADDR` 只在首次初始化前作为默认值使用。初始化完成后，以配置文件为准。

## 当前功能

- 首次初始化
- 登录
- 文件列表
- 上传文件
- 下载文件
- 删除文件/目录
- 新建文件夹
- 存储目录设置
- 单文件上传上限
- 操作审计日志
- EasyTier 组网配置
- EasyTier 启动 / 停止
- 磁盘容量展示
- 局域网访问地址展示
- EasyTier 命令检测与状态显示
- 存储节点身份、容量和在线状态接口（`/api/storage-node`）

## 原型边界

- 默认单管理员。
- Session 存在内存里，重启会失效。
- 密码使用本地盐值哈希保存；后续建议切换到 Argon2id/bcrypt。
- 服务端默认通过外部进程管理 EasyTier；移动端集成源码放在 `third_party/easytier`，当前锁定 EasyTier `v2.6.4`。
- Windows 磁盘容量读取暂未实现。

## 仓库结构

- `server/`：Go 服务端、文件 API、认证、审计和 EasyTier Provider 控制。
- `WEBUI/`：当前内嵌式响应式 Web UI。
- `mobile/`：移动端产品边界和后续 App 工程入口。
- `third_party/`：EasyTier 等第三方集成；不混入核心业务代码。

## 编译与调试

本项目当前是 Go 服务端原型，`mobile/` 只是移动端边界和契约目录，还不是可编译的 App 工程。`mobile` 这个命名是合适的；等真正拆出 Android/iOS 工程后，再按平台拆成 `mobile/android` 和 `mobile/ios`。

```bash
# 在仓库根目录编译
GOCACHE=/tmp/lightnas-go-cache go build -o /tmp/lightnas-server ./server

# 直接运行，便于查看日志
GOCACHE=/tmp/lightnas-go-cache go run ./server

# 运行检查
GOCACHE=/tmp/lightnas-go-cache go test ./...
```

调试时建议使用独立配置和存储目录，避免覆盖现有数据：

```bash
LIGHTNAS_ADDR=127.0.0.1:18080 \
LIGHTNAS_ROOT=/tmp/lightnas-storage \
LIGHTNAS_CONFIG=/tmp/lightnas-config.json \
GOCACHE=/tmp/lightnas-go-cache go run ./server
```

首次完成初始化并登录后，可以调用（下面假设 cookie 已由登录请求写入）：

```bash
curl -b /tmp/lightnas.cookies -c /tmp/lightnas.cookies \
  http://127.0.0.1:18080/api/storage-node
```

该接口返回节点 ID、节点名、虚拟 IP、存储总量、可用量和上报时间。当前它是“存储节点池”的第一版节点信息契约，后续再增加加入码、注册和心跳。
