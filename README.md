<p align="center">
  <img src=".github/assets/heartbeat.jpg" alt="MyGo Music · 网易云心动版" width="100%">
</p>

<p align="center">
  <strong>在「播放方式」里开启心动模式。听完这一首，接着听红心歌曲和新推荐。</strong>
</p>

<p align="center">
  <a href="#windows-安装">Windows 安装</a>　·　<a href="#快速上手">快速上手</a>　·　<a href="#从源码构建">从源码构建</a>　·　<a href="https://github.com/shibaiderman096/mygo-music/archive/refs/heads/main.zip">下载源码</a>　·　<a href="README.en.md">English</a>
</p>

![正在播放页的心动模式。上一首左边是红色心动图标，右侧待播清单展示接下来播放的歌曲。](.github/assets/now-playing.png)

<sub>心动版基于 <a href="https://github.com/egoist/mygo-music">MyGo Music</a> 0.1.27，由社区独立维护。预览使用虚构曲目和原创封面。</sub>

## Windows 安装

拿到心动版 x64 安装程序 `mygo-music-setup-0.1.27.2-amd64.exe` 后，先完全退出 MyGo Music，再双击安装程序。安装完成后可以从开始菜单启动，也可以在向导最后一步勾选创建桌面快捷方式。若下载的是源码压缩包，请先[构建安装程序](#从源码构建)。

> **已安装原版？** 心动版默认沿用原版的安装目录，会替换原版程序。两版共用设置和插件，应用内更新仍指向上游，安装上游更新会换回原版。

如需卸载，在 Windows「设置 → 应用 → 已安装的应用」中找到 MyGo Music，选择「卸载」。卸载会删除整个安装目录，请把音乐文件保存在其他目录。

## 快速上手

1. **准备音源。** 在「插件」中安装支持心动推荐的网易云音乐插件，登录后确认「我喜欢的音乐」里有可播放的歌曲。本仓库提供播放器源码，插件需单独安装。
2. **开启心动。** 播放一首网易云歌曲，点「上一首」左边的 **播放方式** 按钮，选择 **心动模式**。底部播放栏和「正在播放」页都能切换，开启后按钮会变成红色心形。侧栏不再单列入口。
3. **回到原队列。** 在同一菜单选择顺序播放、列表循环、单曲循环或随机播放。也可以点歌曲上方「心动模式」旁的 ×，恢复之前的播放方式。

| 切换时 | 播放器会怎么做 |
| --- | --- |
| 正在听歌，或歌曲已暂停 | 保留当前进度和暂停状态，把推荐排在后面。 |
| 队列为空 | 选中网易云音源后，可直接从第一首推荐开始。 |
| 正听到一首新推荐 | 退出时让这首歌播完，再接回原队列。 |
| 推荐还没返回就换歌 | 丢弃过期的推荐结果，保留新选择。 |

<a name="plugins"></a>

<details>
<summary><strong>只看到随机和循环按钮？</strong></summary>

播放控件跟随当前歌曲的音源。听本地音乐、播客或其他音源时，播放器保留原来的控件。请先切到网易云歌曲，并确认运行的是心动版。

兼容插件的 ID 为 `netease-music`，需提供 `stations` 和 `stationNext`，且电台列表包含 `heartbeat`。首次加载电台列表前，播放器通过插件清单中 `page` 为 `heartbeat` 的导航项识别此功能。心动版会自动隐藏这个重复入口，无需手动编辑清单。

</details>

## 从源码构建

安装 [Go](https://go.dev/dl/)（版本见 [go.mod](go.mod)）和 [Bun](https://bun.sh/)。在 Windows 上，从项目根目录运行以下命令构建 x64 安装程序。

```sh
go tool mygo build -platform windows/amd64 -version 0.1.27.2
```

首次构建时，MyGo 会按需下载 NSIS。生成的安装程序位于 `build/windows-amd64/mygo-music-setup-0.1.27.2-amd64.exe`。

[开发与测试](README.en.md#build) · [插件开发](README.en.md#plugins) · [MCP 接入](README.en.md#coding-agents) · [上游项目](https://github.com/egoist/mygo-music) · [AGPL-3.0](LICENSE)
