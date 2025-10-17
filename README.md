# LRCLIB CLI

这是一个使用 Go 语言编写的命令行工具，用于与 LRCLIB API 交互，搜索和获取歌词。

## 功能

- 搜索歌曲的歌词（通过歌曲名、艺术家名和可选的专辑名）
- 通过关键词搜索歌词
- 通过 LRCLIB ID 获取歌词
- 保存歌词到本地文件

## 安装

1. 确保你已经安装了 Go 1.21 或更高版本
2. 克隆或下载此项目
3. 进入项目目录

## 使用方法

### 搜索歌词

#### 按音轨/艺术家/专辑搜索

```bash
go run main.go search <track_name> <artist_name> [album_name]
```

例如：

```bash
go run main.go search "Shape of You" "Ed Sheeran"
```

#### 按关键词搜索

```bash
go run main.go keyword <query>
```

例如：

```bash
go run main.go keyword "Shape of You"
```

### 通过 ID 获取歌词

```bash
go run main.go get <id>
```

例如：

```bash
go run main.go get 13065187
```

### 保存歌词到本地

通过ID获取歌词时支持保存选项，使用 `--save` 或 `-s` 参数：

- 保存为纯文本格式（默认）：`--save` 或 `-s`
- 保存为同步LRC格式：`--save synced` 或 `-s synced`

例如：

```bash
# 通过ID获取并保存歌词
go run main.go get 15850 --save
```

## 命令说明

- `search`: 搜索歌词。需要歌曲名和艺术家名，专辑名是可选的。
- `keyword`: 通过关键词搜索歌词。
- `get`: 通过 LRCLIB ID 获取特定歌词。

## API 说明

此工具使用 LRCLIB 的公共 API，无需 API 密钥，没有速率限制。

- API 文档: `https://lrclib.net/docs`
- API 基础 URL: `https://lrclib.net/api`

## 数据结构

返回的歌词数据包含以下字段：

- `ID`: 歌词在 LRCLIB 中的唯一标识符
- `TrackName`: 歌曲名
- `ArtistName`: 艺术家名
- `AlbumName`: 专辑名
- `Duration`: 歌曲时长（秒）
- `Instrumental`: 是否为器乐曲
- `PlainLyrics`: 纯文本歌词
- `SyncedLyrics`: 带时间戳的同步歌词

## 依赖

此项目不依赖任何外部库，只使用 Go 标准库。
