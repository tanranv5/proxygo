# ProxyGo

一个基于 Go 的轻量代理池服务。程序会从公开代理源抓取 HTTP/SOCKS5 代理，验证可用性后写入 SQLite，并对外暴露一个统一的本地 HTTP 代理入口，同时提供带登录的 Web 管理后台。

## 功能概览

- 启动时自动抓取并验证代理
- 后台定时抓取新代理
- 后台定时健康检查，自动清理不可用代理
- 聚合 HTTP 和 SOCKS5 上游代理，对外统一提供 HTTP 代理端口
- 支持普通 HTTP 请求和 HTTPS `CONNECT` 隧道转发
- 内置 WebUI，支持查看统计、筛选代理、删除代理、手动触发抓取、查看日志、修改部分运行参数
- 使用 SQLite 持久化代理池数据

## 项目结构

```text
.
├── main.go               # 程序入口
├── config/               # 默认配置、配置加载与保存
├── fetcher/              # 代理源抓取
├── validator/            # 代理可用性验证
├── checker/              # 周期健康检查
├── storage/              # SQLite 存储
├── proxy/                # 对外 HTTP 代理服务
├── webui/                # 登录页、仪表盘、API
├── logger/               # 内存日志 + stdout 输出
├── Dockerfile
└── docker-compose.yml
```

## 运行要求

- Go `1.25`
- 需要可用的 CGO 编译环境
  - 项目依赖 `github.com/mattn/go-sqlite3`
  - 本地构建通常需要 `gcc` / Xcode Command Line Tools

## 快速开始

### 本地运行

```bash
go run .
```

或先编译再启动：

```bash
go build -o proxy-pool .
./proxy-pool
```

程序启动后会：

1. 加载默认配置或读取 `config.json`
2. 初始化 SQLite 数据库
3. 启动 WebUI
4. 立即抓取一次代理并开始验证
5. 启动定时抓取和健康检查
6. 在 `:7777` 启动统一代理服务

### 默认端口

- 代理服务：`127.0.0.1:7777` 或 `:7777`
- WebUI：`http://127.0.0.1:7778`

### 使用聚合代理

例如：

```bash
curl -x http://127.0.0.1:7777 https://httpbin.org/ip
```

也可以给命令行程序设置环境变量：

```bash
export http_proxy=http://127.0.0.1:7777
export https_proxy=http://127.0.0.1:7777
```

如果希望本次请求优先走指定国家的上游代理，可以给代理请求增加头：

```bash
curl -x http://127.0.0.1:7777 \
  --proxy-header 'X-Proxy-Country: US' \
  https://httpbin.org/ip
```

这里要注意，控制代理选择的头必须使用 `--proxy-header` 传给本地代理；如果用普通 `-H`，这个头会发给目标网站，而不是发给代理。

默认会排除 `CN` 代理；只有显式指定 `X-Proxy-Country: CN` 时才会使用中国代理。

如果希望优先使用某个固定代理地址，可以显式指定完整 `host:port`：

```bash
curl -x http://127.0.0.1:7777 \
  --proxy-header 'X-Proxy-Address: 72.56.96.98:1080' \
  https://httpbin.org/ip
```

也支持只固定某个 IP，由程序在当前池子里优先选择这个 IP 对应的代理：

```bash
curl -x http://127.0.0.1:7777 \
  --proxy-header 'X-Proxy-IP: 72.56.96.98' \
  https://httpbin.org/ip
```

如果指定的固定地址或 IP 当前不可用，程序会自动回退到其他可用代理，而不是直接失败。

默认情况下，代理服务会尽量复用同一个客户端上一次成功使用的上游代理，以减少出口 IP 频繁变化。

如果你明确希望本次请求跳过粘性复用、直接随机选择代理，可以传：

```bash
curl -x http://127.0.0.1:7777 \
  --proxy-header 'X-Proxy-Random: 1' \
  https://httpbin.org/ip
```

也支持按协议进一步约束：

```bash
curl -x http://127.0.0.1:7777 \
  --proxy-header 'X-Proxy-Country: JP' \
  --proxy-header 'X-Proxy-Protocol: socks5' \
  https://httpbin.org/ip
```

## Docker

### 使用 Dockerfile

```bash
docker build -t proxygo .
docker run -d \
  --name proxygo \
  -p 127.0.0.1:7777:7777 \
  -p 7778:7778 \
  -e TZ=Asia/Shanghai \
  -e DATA_DIR=/app/data \
  -v "$(pwd)/data:/app/data" \
  proxygo
```

### 使用 docker-compose.yml

```bash
docker compose up -d --build
```

当前仓库中的 `docker-compose.yml` 有两个前提：

- 它会将 `./data` 挂载到容器内 `/app/data`
- 它依赖一个已存在的外部网络 `cursor2api_default`

如果宿主机没有这个网络，需要先创建，或者直接修改 `docker-compose.yml` 中的网络配置。

## 数据目录

程序支持通过 `DATA_DIR` 指定数据目录。

- 未设置 `DATA_DIR` 时：
  - 数据库默认写到项目根目录 `proxy.db`
  - 配置文件默认读取/写入项目根目录 `config.json`
- 设置 `DATA_DIR=/app/data` 时：
  - 数据库路径变为 `/app/data/proxy.db`
  - 配置文件路径变为 `/app/data/config.json`

## 配置说明

### 可持久化配置

当前版本只会从 `config.json` 读取并保存以下 4 个字段：

```json
{
  "fetch_interval": 30,
  "check_interval": 10,
  "validate_concurrency": 300,
  "validate_timeout": 3
}
```

字段含义：

- `fetch_interval`：定时抓取间隔，单位分钟
- `check_interval`：健康检查间隔，单位分钟
- `validate_concurrency`：并发验证数量
- `validate_timeout`：单个代理验证超时，单位秒

这些参数既可以通过编辑 `config.json` 修改，也可以在 WebUI 的“系统设置”中在线保存。

### 当前代码中的默认值

除上面 4 项外，其余配置目前来自代码默认值：

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `WebUIPort` | `:7778` | Web 管理后台端口 |
| `ProxyPort` | `:7777` | 对外统一代理端口 |
| `DBPath` | `proxy.db` 或 `${DATA_DIR}/proxy.db` | SQLite 数据库路径 |
| `ValidateURL` | `https://cursor.com/api/auth/me` | 验证目标地址 |
| `MaxResponseMs` | `2500` | 最大可接受延迟，毫秒 |
| `MaxFailCount` | `3` | 失败阈值字段已定义，但当前运行逻辑未完整使用 |
| `MaxRetry` | `3` | 请求失败后的重试次数 |

## WebUI

访问地址：

- `http://127.0.0.1:7778`

提供的功能：

- 登录鉴权
- 展示代理总数、HTTP 数量、SOCKS5 数量
- 按协议、国家筛选代理
- 列表国家筛选与抓取地区选择分离
- 代理列表展示地址、国家、协议、来源、添加时间
- 删除单个代理
- 手动触发指定地区抓取
- 查看最近日志
- 在线修改抓取/校验参数

### 登录密码说明

默认密码为 `proxygo`，程序启动时会在日志中提示。

可通过环境变量 `WEBUI_PASSWORD` 自定义密码：

```bash
# 本地运行
WEBUI_PASSWORD=your-password go run .

# Docker
docker run -e WEBUI_PASSWORD=your-password ...
```

也可以在 `docker-compose.yml` 的 `environment` 中添加：

```yaml
- WEBUI_PASSWORD=your-password
```

## API 概览

除 `/login` 和 `/logout` 外，其余管理 API 都要求已登录会话。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `GET` | `/` | 仪表盘页面 |
| `GET/POST` | `/login` | 登录页面 / 提交登录 |
| `GET` | `/logout` | 退出登录 |
| `GET` | `/api/stats` | 代理统计信息 |
| `GET` | `/api/proxies?protocol=http&country=US` | 查询代理列表，可按协议、国家筛选 |
| `GET` | `/api/proxy/addresses?address=1.2.3&count=20&format=txt` | 获取可用代理地址列表，支持地址过滤、数量限制、`json/txt` 返回；也可带 `key` 直连 |
| `GET` | `/api/proxy/random?protocol=http&country=US&ip=1.2.3.4` | 获取一个匹配条件的代理，也支持优先指定地址或 IP |
| `POST` | `/api/proxy/delete` | 删除指定代理 |
| `POST` | `/api/fetch?country=US` | 手动触发一次抓取，可指定国家 |
| `GET` | `/api/logs` | 获取最近 200 条日志 |
| `GET/POST` | `/api/config` | 读取/保存运行参数 |

## 代理抓取与校验逻辑

如果只想直接拉可用地址列表，不走登录会话，可以请求：

```bash
curl 'http://127.0.0.1:7778/api/proxy/addresses?key=tanran&count=20&format=txt'
```

这里的 `key` 实际校验的是当前 WebUI 密码；如果你修改了 `WEBUI_PASSWORD`，这里也要传新的值。

返回代理列表和运行时选上游时，默认都会排除 `CN` 代理；只有显式传 `country=CN` 时才会返回中国代理。

如果想通过管理接口拿指定地址或指定 IP 对应的代理，也可以这样请求：

```bash
curl 'http://127.0.0.1:7778/api/proxy/random?key=tanran&address=72.56.96.98:1080'
curl 'http://127.0.0.1:7778/api/proxy/random?key=tanran&ip=72.56.96.98'
```

其中 `address` 会优先精确匹配 `host:port`，`ip` 会优先匹配该 IP 下的代理；如果当前指定目标不可用，运行时请求会自动回退到其他可用代理。

如果不显式指定 `address` 或 `ip`，运行时默认会优先复用当前客户端上一次成功的代理；只有传 `X-Proxy-Random: 1` 时才会强制随机。

当前实现会并发抓取多个代理源，然后做去重与验证。默认启用的来源包括：

- `https://github.com/CharlesPikachu/freeproxy`
- `https://github.com/proxifly/free-proxy-list`
- `https://github.com/iplocate/free-proxy-list`
- `https://github.com/TheSpeedX/PROXY-List`
- `https://github.com/Thordata/awesome-free-proxy-list`

抓取器同时支持纯文本列表和 JSON 列表，并会记录代理的 `country` 与 `source` 元数据。

当通过 `country` 参数触发抓取时，会优先使用可提供国家信息的源，并补充 `iplocate` 的国家专属列表，例如：

```bash
curl -X POST 'http://127.0.0.1:7778/api/fetch?country=US'
```

验证规则：

- 仅接受 HTTP `200` 或 `204`
- 响应超时或延迟超过 `MaxResponseMs` 的代理会被丢弃
- 默认验证目标为 `https://cursor.com/api/auth/me`

## 日志

- 日志会输出到进程标准输出
- 同时会保留最近 500 条在内存中供 WebUI 展示
- `/api/logs` 当前返回最近 200 条日志

## 当前实现限制

- `config.json` 目前只持久化 4 个字段，不包含端口、密码哈希、验证 URL 等配置
- WebUI 登录密码不能在线修改
- 代理请求失败时，运行逻辑倾向于直接删除上游代理，`MaxFailCount` 目前没有完整参与主流程
- 日志没有单独写文件，管理端看到的是内存中的最近日志窗口

## 适用场景

- 在本机快速聚合一批公开代理，提供给命令行或程序统一使用
- 临时验证免费 HTTP / SOCKS5 代理的可用性
- 通过简单 Web 面板查看当前代理池状态

如果后续要继续完善，优先建议补这几项：

- 支持通过配置文件完整覆盖所有默认参数
- 支持自定义代理源并真正接入抓取器
- 支持 WebUI 密码初始化和修改
- 为失败计数、重试和删除策略补齐一致的状态流转
- 增加自动化测试

## 致谢

认可 [LINUX DO](https://linux.do/)
