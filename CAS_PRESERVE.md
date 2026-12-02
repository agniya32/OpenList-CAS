# CAS 合并上游时必须保留的改动

合并 `OpenListTeam/OpenList` 后请核对以下内容，冲突时优先保留本仓库（CAS）版本。

## 1. 管理员

- `internal/bootstrap/data/user.go`：首次启动自动创建 admin，`random.String(8)` 打印密码

## 2. .cas 框架

- `internal/casmeta/`
- `internal/driver/cas.go`
- `drivers/local/cas.go`
- `drivers/local/meta.go` 中的 GenerateCAS 等相关字段

## 3. 189 / 天翼

- `drivers/189pc/cas_*.go`
- `drivers/189pc/meta.go` 中 generate_cas / restore / delete_source 等配置
- `drivers/189pc/driver.go` 中与 CAS 挂钩的逻辑

## 4. OneDrive

- `drivers/onedrive`、`drivers/onedrive_app`：`SnippetProxy`、`GetFileById`、`Link()` 包装逻辑

## 5. Terabox

- `drivers/terabox`：`SnippetProxy`、最终 CDN 解析、`wrapSnippetProxy`

## 6. 光鸭 GuangYaPan

- `drivers/guangyapan`：`SnippetProxy`（account `/gyp/account` + api `/gyp/api` + 下载 `/d/`）
- Origin/Referer、下载字段兼容、Snippet 下超时与 `apiCtx`

## 7. 在线压缩

- `internal/fs/compress.go`
- `server/handles/archive.go`（`/fs/archive/compress`、`per_item`）
- `internal/bootstrap/task.go` 中 Compress 任务管理器
- `compress_task_threads_num` / `compress_min_free_gb` 设置项

## 8. 前端 overlay

- `frontend-overlay/`（压缩菜单、任务页、i18n 等）
- `.github/workflows/beta_release.yml` 中应用 overlay 的步骤

## 9. Cloudflare Snippet

- `cloudflare-snippet/od_proxy_snippet.js`
- `cloudflare-snippet/deploy.sh`
- `cloudflare-snippet/README.md`

## 10. CI

- `.github/workflows/beta_release.yml`：产物上传 GitHub Releases
- `.github/workflows/sync_upstream.yml`：同步工作流

## 本地一键同步

```bash
bash scripts/sync-upstream.sh
```

## Actions

仓库 → Actions → **Sync upstream OpenList** → Run workflow
