# Cloudflare Snippet（OpenList-CAS）

用于：

1. **下载短链** `/d/{base64url(url)}` → OneDrive 302 / Terabox·光鸭 OSS 302 或 fetch  
2. **光鸭全站 API 反代**（解决服务器无法直连国内域名）  
   - `/gyp/account/*` → `https://account.guangyapan.com/*`  
   - `/gyp/api/*` → `https://api.guangyapan.com/*`  
3. **通用反代** `/u/{base64url(url)}`（白名单域名）

## 路径一览

| 路径 | 作用 |
|------|------|
| `/d/{base64url}` | 下载/播放短链 |
| `/gyp/account/...` | 光鸭登录 / token |
| `/gyp/api/...` | 光鸭业务 API |
| `/u/{base64url}` | 白名单主机通用反代 |

## 白名单主机

- OneDrive / SharePoint / 1drv / svc.ms  
- Terabox / teraboxcdn  
- `*.guangyapan.com`、`account.` / `api.guangyapan.com`  
- `*.aliyuncs.com` / OSS 相关  

## 部署

### 前置

1. Cloudflare 站点已接入（子域名如 `dl.你的域名`）  
2. API Token 权限：`Account` 下 Snippets 相关编辑，或 Zone 的 Snippets 编辑  
3. 环境变量：

```bash
export CF_API_TOKEN=你的令牌
export CF_ZONE_ID=区域ID
export CF_SNIPPET_HOST=dl.你的域名
```

### 一键部署

```bash
bash cloudflare-snippet/deploy.sh
```

### 手动（等价）

```bash
# 上传 Snippet 代码
curl -X PUT \
  -H "Authorization: Bearer $CF_API_TOKEN" \
  -F "files=@cloudflare-snippet/od_proxy_snippet.js;filename=od_proxy_snippet.js;type=application/javascript+module" \
  -F 'metadata={"main_module":"od_proxy_snippet.js"}' \
  "https://api.cloudflare.com/client/v4/zones/$CF_ZONE_ID/snippets/od_download_redirect"

# 规则（替换 HOST）
curl -X PUT \
  -H "Authorization: Bearer $CF_API_TOKEN" \
  -H "Content-Type: application/json" \
  --data '{
    "rules": [{
      "expression": "(http.host eq \"dl.example.com\" and (starts_with(http.request.uri.path, \"/d/\") or starts_with(http.request.uri.path, \"/gyp/\") or starts_with(http.request.uri.path, \"/u/\")))",
      "snippet_name": "od_download_redirect",
      "description": "OpenList Snippet: /d + /gyp + /u",
      "enabled": true
    }]
  }' \
  "https://api.cloudflare.com/client/v4/zones/$CF_ZONE_ID/snippets/snippet_rules"
```

## OpenList 驱动配置

在存储里设置：

```text
snippet_proxy = https://dl.你的域名
```

支持驱动：

- **OneDrive** / SharePoint：下载走 `/d/...`  
- **Terabox**：下载走 `/d/...`（建议先解析到最终 CDN）  
- **GuangYaPan（光鸭）**：登录+API 走 `/gyp/*`，下载走 `/d/...`  

## 说明

- 光鸭 OSS 默认 **302**；需要同域 CORS/Range 时可在 URL 加 `?proxy=1` 强制 fetch。  
- Snippet 跑在 Cloudflare 边缘，OpenList 主机只需能访问 `dl.你的域名`，不必直连国内光鸭域名。  
