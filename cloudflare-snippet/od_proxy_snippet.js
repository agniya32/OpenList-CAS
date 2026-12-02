const TERABOX_UA =
  "terabox;1.37.0.7;PC;PC-Windows;10.0.22631;WindowsTeraBox";

export default {
  async fetch(request) {
    const url = new URL(request.url);

    if (request.method === "OPTIONS") {
      return new Response(null, { status: 204, headers: corsHeaders(request) });
    }

    // GuangYaPan account API reverse proxy
    // https://dl.xxx/gyp/account/v1/auth/token → https://account.guangyapan.com/v1/auth/token
    if (url.pathname === "/gyp/account" || url.pathname.startsWith("/gyp/account/")) {
      const rest = url.pathname.slice("/gyp/account".length) || "/";
      const target = "https://account.guangyapan.com" + rest + url.search;
      return fullReverseProxy(request, target, { preserveHost: false });
    }

    // GuangYaPan business API reverse proxy
    if (url.pathname === "/gyp/api" || url.pathname.startsWith("/gyp/api/")) {
      const rest = url.pathname.slice("/gyp/api".length) || "/";
      const target = "https://api.guangyapan.com" + rest + url.search;
      return fullReverseProxy(request, target, { preserveHost: false });
    }

    // Generic allowed-host proxy: /u/{base64url(fullUrl)}
    if (url.pathname.startsWith("/u/")) {
      const encoded = url.pathname.slice(3);
      let target;
      try {
        target = b64urlDecode(encoded);
      } catch {
        return new Response("Bad link encoding", { status: 400 });
      }
      let targetUrl;
      try {
        targetUrl = new URL(target);
      } catch {
        return new Response("Bad target URL", { status: 400 });
      }
      if (!isAllowed(targetUrl.hostname)) {
        return new Response("Forbidden host: " + targetUrl.hostname, {
          status: 403,
          headers: corsHeaders(request),
        });
      }
      return fullReverseProxy(request, target, { preserveHost: false });
    }

    // Download short-link: /d/{base64url}
    if (url.pathname.startsWith("/d/")) {
      const encoded = url.pathname.slice(3);
      if (!encoded) {
        return new Response("Missing link", { status: 400 });
      }
      let target;
      try {
        target = b64urlDecode(encoded);
      } catch {
        return new Response("Bad link encoding", { status: 400 });
      }
      let targetUrl;
      try {
        targetUrl = new URL(target);
      } catch {
        return new Response("Bad target URL", { status: 400 });
      }
      if (!isAllowed(targetUrl.hostname)) {
        return new Response("Forbidden host: " + targetUrl.hostname, {
          status: 403,
          headers: corsHeaders(request),
        });
      }
      if (isOneDriveHost(targetUrl.hostname)) {
        return Response.redirect(target, 302);
      }
      const h = targetUrl.hostname.toLowerCase();
      if (h === "d.terabox.com" || h === "www.terabox.com") {
        return new Response(
          "Intermediate d.terabox.com link; resolve to final CDN first.",
          { status: 502, headers: corsHeaders(request) }
        );
      }
      // GuangYa / OSS: default 302; ?proxy=1 forces fetch
      if (isGuangYaHost(targetUrl.hostname) && !wantsProxy(request)) {
        return Response.redirect(target, 302);
      }
      return proxyFetch(request, target);
    }

    return fetch(request);
  },
};

function b64urlDecode(encoded) {
  const b64 = encoded.replace(/-/g, "+").replace(/_/g, "/");
  const pad = b64.length % 4 === 0 ? "" : "=".repeat(4 - (b64.length % 4));
  return atob(b64 + pad);
}

function wantsProxy(request) {
  const q = new URL(request.url).searchParams;
  return q.get("proxy") === "1" || q.get("fetch") === "1";
}

function corsHeaders(request) {
  const h = new Headers();
  h.set("Access-Control-Allow-Origin", "*");
  h.set("Access-Control-Allow-Methods", "GET, HEAD, POST, PUT, PATCH, DELETE, OPTIONS");
  h.set(
    "Access-Control-Allow-Headers",
    request.headers.get("Access-Control-Request-Headers") ||
      "Range, Content-Type, Authorization, X-Device-Id, X-Client-Id, Did, Dt, Accept"
  );
  h.set(
    "Access-Control-Expose-Headers",
    "Content-Range, Accept-Ranges, Content-Length, Content-Type, Content-Disposition"
  );
  h.set("Access-Control-Max-Age", "86400");
  return h;
}

function isOneDriveHost(h) {
  h = (h || "").toLowerCase();
  return (
    h.endsWith(".sharepoint.com") ||
    h.endsWith(".sharepoint.cn") ||
    h.endsWith(".onedrive.com") ||
    h.endsWith(".onedrive.live.com") ||
    h.includes("sharepoint") ||
    h.includes("1drv.com") ||
    h.endsWith(".svc.ms") ||
    h.endsWith("storage.live.com")
  );
}

function isTeraboxHost(h) {
  h = (h || "").toLowerCase();
  return (
    h.endsWith(".terabox.com") ||
    h.endsWith(".teraboxcdn.com") ||
    h.includes("terabox")
  );
}

function isGuangYaHost(h) {
  h = (h || "").toLowerCase();
  return (
    h.endsWith(".guangyapan.com") ||
    h === "guangyapan.com" ||
    h === "account.guangyapan.com" ||
    h === "api.guangyapan.com" ||
    h.endsWith(".aliyuncs.com") ||
    h.endsWith(".aliyun.com") ||
    h.includes("oss-") ||
    h.includes(".oss.")
  );
}

function isAllowed(h) {
  return isOneDriveHost(h) || isTeraboxHost(h) || isGuangYaHost(h);
}

/** Full reverse proxy: method + body + most headers (API login/list). */
async function fullReverseProxy(request, target, opts) {
  const headers = new Headers();
  const skip = new Set([
    "host",
    "cf-connecting-ip",
    "cf-ray",
    "cf-visitor",
    "cf-ipcountry",
    "x-forwarded-for",
    "x-forwarded-proto",
    "x-real-ip",
    "connection",
    "content-length",
  ]);
  for (const [k, v] of request.headers) {
    if (skip.has(k.toLowerCase())) continue;
    headers.set(k, v);
  }
  if (!headers.has("User-Agent")) {
    headers.set(
      "User-Agent",
      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
    );
  }

  const init = {
    method: request.method,
    headers,
    redirect: "follow",
  };
  if (request.method !== "GET" && request.method !== "HEAD") {
    init.body = request.body;
    // @ts-ignore
    init.duplex = "half";
  }

  let upstream;
  try {
    upstream = await fetch(target, init);
  } catch (e) {
    return new Response("Upstream failed: " + String(e), {
      status: 502,
      headers: corsHeaders(request),
    });
  }

  const out = new Headers();
  const c = corsHeaders(request);
  c.forEach((v, k) => out.set(k, v));
  for (const [k, v] of upstream.headers) {
    const lk = k.toLowerCase();
    if (lk === "transfer-encoding" || lk === "connection") continue;
    out.set(k, v);
  }
  return new Response(upstream.body, { status: upstream.status, headers: out });
}

async function proxyFetch(request, target) {
  const targetUrl = new URL(target);
  const headers = new Headers();
  const incoming = request.headers;
  const host = targetUrl.hostname.toLowerCase();

  if (isTeraboxHost(host)) {
    headers.set("User-Agent", TERABOX_UA);
  } else {
    const ua = incoming.get("User-Agent");
    headers.set(
      "User-Agent",
      ua ||
        "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
    );
  }

  for (const name of ["Range", "If-Range", "If-None-Match", "If-Modified-Since"]) {
    const v = incoming.get(name);
    if (v) headers.set(name, v);
  }

  let upstream;
  try {
    upstream = await fetch(target, {
      method: request.method === "HEAD" ? "HEAD" : "GET",
      headers,
      redirect: "follow",
    });
  } catch (e) {
    return new Response("Upstream fetch failed: " + String(e), {
      status: 502,
      headers: corsHeaders(request),
    });
  }

  const out = corsHeaders(request);
  const ct = upstream.headers.get("Content-Type") || "";
  for (const name of [
    "Content-Type",
    "Content-Length",
    "Content-Range",
    "Accept-Ranges",
    "ETag",
    "Last-Modified",
    "Cache-Control",
  ]) {
    const v = upstream.headers.get(name);
    if (v) out.set(name, v);
  }

  if (ct.startsWith("video/") || ct.startsWith("audio/")) {
    out.set("Content-Disposition", "inline");
  } else if (ct.includes("json")) {
    const body = await upstream.text();
    out.set("Content-Type", "application/json; charset=UTF-8");
    return new Response(body, {
      status: upstream.status >= 400 ? upstream.status : 502,
      headers: out,
    });
  } else {
    const cd = upstream.headers.get("Content-Disposition");
    if (cd) out.set("Content-Disposition", cd.replace(/attachment/gi, "inline"));
  }

  if (request.method === "HEAD") {
    return new Response(null, { status: upstream.status, headers: out });
  }
  return new Response(upstream.body, { status: upstream.status, headers: out });
}
