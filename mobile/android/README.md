# Light NAS Android MVP

当前版本提供：

- 配置 Light NAS 地址；
- 每次请求先探测局域网地址，失败后自动回退到 EasyTier 虚拟地址；
- 用户名密码登录；
- 查询 `/api/storage-node`；
- Android 文件选择器选择文件并上传到 `/api/upload?path=/`。

## 编译

需要 JDK 17、Android SDK 34 和 Gradle 8.2+：

```bash
cd mobile/android
gradle assembleDebug
adb install -r app/build/outputs/apk/debug/app-debug.apk
```

App 中分别填写局域网地址和 EasyTier 虚拟地址。登录、节点查询和上传每次都会重新探测，局域网可用时优先走局域网；局域网不可用时回退到 EasyTier 地址。

EasyTier JNI 尚未接入；本工程已经把网络访问和上传链路独立出来，下一步接入 VPN/JNI 后只需让 `baseUrl` 切换到虚拟网络地址。
