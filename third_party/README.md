# Third-party integrations

这里放外部依赖的源码、构建说明或锁定版本信息。第三方代码不属于 Light NAS 的核心业务代码。

## EasyTier

EasyTier 作为 Git submodule 放在 `third_party/easytier`，当前锁定官方 `v2.6.4`（commit `8428a89d2dabc94c97d370ec607c6ca142473626`）。服务端默认仍通过外部 `easytier-core` 进程接入；移动端需要单独构建 Android JNI / iOS VPN 集成。

更新策略：每次升级显式切换到经过测试的官方 tag，并更新父仓库记录；不要让生产构建无条件追踪 `main`。
