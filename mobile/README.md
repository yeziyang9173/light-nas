# Light NAS Mobile

移动端暂未加入具体 Flutter/Android/iOS 工程，先固定产品边界和服务端契约。

目标链路：

1. 局域网发现或扫码配对 Light NAS。
2. 保存设备凭证，而不是让用户记住 IP。
3. 在外部网络下通过 EasyTier/其他 Provider 连接。
4. 首版支持选择文件、上传进度和失败重试。

移动端是独立安装的 API 客户端，不在 Docker 或 Go 服务进程里运行。
