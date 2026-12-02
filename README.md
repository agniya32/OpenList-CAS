# OpenList-CAS

基于 [OpenList](https://github.com/OpenListTeam/OpenList) 的非官方增强版本。

在保留上游能力的同时，本仓库增加了：

1. **`.cas` 元数据工作流**（天翼 189 / Local 等）  
2. **Cloudflare Snippet 代理**（OneDrive / Terabox / 光鸭 下载与光鸭全站 API）  
3. **同存储在线压缩上传**（Compress 任务）  
4. 合并上游时需长期保留的 CAS 改动清单（见 [CAS_PRESERVE.md](./CAS_PRESERVE.md)）

**当前状态**：定期同步 OpenList main，并保留本仓库 CAS / Snippet / 压缩等补丁。

---

## ✨ TL;DR

### `.cas` 工作流

- 上传后可自动生成 `.cas`
- 可生成后删除源文件 / 恢复后删除 `.cas`
- 支持从 `.cas` 恢复与临时播放

### Cloudflare Snippet

- 下载短链：`https://dl.域名/d/{base64url(原始URL)}`
- 光鸭 API 反代：`/gyp/account/*`、`/gyp/api/*`（解决服务器无法直连国内）
- 代码与部署脚本：[cloudflare-snippet/](./cloudflare-snippet/)

### 在线压缩

- 右键「压缩」：把选中文件/文件夹打成 zip 并上传回网盘
- 支持「每个选中项单独压缩」/ 单文件夹展开子项批量压缩
- 流量设置：`compress_task_threads_num`、`compress_min_free_gb`（防临时盘写满）

---

## 🔧 CAS 核心特性

- 自动生成 `.cas` 元数据文件
- 支持生成后删除源文件、恢复后删除 `.cas`
- 自动扫描监控目录恢复 `.cas`
- `.cas` 作为视频播放入口
- 删除时同步清理回收站
- 家庭传输联动（减少个人空间流量限制影响）

详细配置见下文与 [README_CAS.md](./README_CAS.md)。

---

## 🌐 Cloudflare Snippet Proxy

### 支持驱动

| 驱动 | `snippet_proxy` | 行为 |
|------|-----------------|------|
| OneDrive / SharePoint | 下载 | `/d/...` → 302 到 Graph/CDN |
| Terabox | 下载 | `/d/...` → fetch/302 到 CDN |
| **GuangYaPan（光鸭）** | **登录 + API + 下载** | `/gyp/account`、`/gyp/api` 反代；下载 `/d/...` |

### 存储配置示例

```text
snippet_proxy = https://dl.example.com
```

### 部署

见 **[cloudflare-snippet/README.md](./cloudflare-snippet/README.md)**：

```bash
export CF_API_TOKEN=...
export CF_ZONE_ID=...
export CF_SNIPPET_HOST=dl.你的域名
bash cloudflare-snippet/deploy.sh
```

规则表达式（示例）：

```text
(http.host eq "dl.你的域名" and (starts_with(http.request.uri.path, "/d/") or starts_with(http.request.uri.path, "/gyp/") or starts_with(http.request.uri.path, "/u/")))
```

---

## 📦 在线压缩（Compress）

| 能力 | 说明 |
|------|------|
| API | `POST /api/fs/archive/compress` |
| `per_item` | 每个选中项（或单目录下每个直接子项）单独打 zip |
| 任务页 | 管理 → 任务 → 压缩 |
| 流量设置 | `compress_task_threads_num`（默认 1）、`compress_min_free_gb`（默认 5） |

压缩会在服务器 `temp_dir` 生成临时 zip，请保证磁盘空间充足。

---

## ⚙️ `.cas` 配置说明

### 189CloudPC

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `Generate cas` | `false` | 上传文件后生成 `.cas` |
| `Delete source` | `false` | 生成 `.cas` 后删除源文件并清理回收站 |
| `Restore source from cas` | `false` | 根据 `.cas` 恢复源文件 |
| `Delete CAS after restore` | `false` | 恢复成功后删除 `.cas` |
| `Auto restore existing cas` | `false` | 自动扫描并恢复监控目录中的 `.cas` |
| `Auto restore existing cas paths` | 空 | 监控路径，每行一个；空则不监控 |
| `CAS ext allowlist` | 空 | 扩展名白名单，空表示全部 |
| `CAS download restore` | `false` | 下载 `.cas` 时恢复真实文件 |

### Local

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `Generate cas` | `false` | 上传后生成 `.cas` |
| `Delete source` | `false` | 生成后删除源文件 |

### 支持驱动（`.cas`）

| 驱动 | 生成 | 删源 | 恢复 | 自动恢复 | 删 `.cas` | 播放 |
| --- | --- | --- | --- | --- | --- | --- |
| `189CloudPC` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| `Local` | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |

---

## 📝 本仓库相对上游的主要改动（摘要）

合并上游时请对照 [CAS_PRESERVE.md](./CAS_PRESERVE.md)，优先保留本仓库版本。

| 类别 | 内容 |
|------|------|
| 管理员 | 首次启动随机密码创建 admin |
| `.cas` | `internal/casmeta`、189/Local 相关 |
| OneDrive | `snippet_proxy`、按 ID 取文件、Link 包装 |
| Terabox | `snippet_proxy`、最终 CDN 解析 |
| 光鸭 | `snippet_proxy` 全站（account/api/download）、超时与 Origin/Referer |
| 压缩 | `CompressUploadTask`、流量线程/磁盘预检、前端菜单与任务页 |
| 前端 overlay | `frontend-overlay/`（压缩/任务 i18n 等） |
| Snippet | `cloudflare-snippet/` 源码与部署脚本 |
| CI | beta Release、上游同步工作流 |

---

## 🔗 与上游

- 上游：[OpenListTeam/OpenList](https://github.com/OpenListTeam/OpenList)
- 本仓库为非官方增强分支

同步：

```bash
bash scripts/sync-upstream.sh
# 或 Actions → Sync upstream OpenList
```

---

## 📜 免责声明

1. 仅供学习与技术研究。  
2. 请遵守法律法规及各网盘服务条款。  
3. 使用风险由使用者自行承担。  
4. 非官方修改，不代表上游立场。  

## 📜 致谢

- OpenList 上游维护者  
- GitYuA/OpenList-CAS 的 `.cas` 工作流思路  
