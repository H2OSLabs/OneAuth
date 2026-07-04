export default {
  async fetch(request, env) {
    const url = new URL(request.url);

    // 简单鉴权：必须带 key 参数
    if (url.searchParams.get("key") !== env.AUTH_KEY) {
      return new Response("Unauthorized", { status: 403 });
    }

    const subUrl = url.searchParams.get("url");
    if (!subUrl) {
      return new Response("Missing url parameter", { status: 400 });
    }

    try {
      const resp = await fetch(subUrl, {
        headers: {
          "User-Agent": "ClashforWindows/0.20.39",
        },
      });

      const body = await resp.text();
      return new Response(body, {
        status: resp.status,
        headers: {
          "Content-Type": resp.headers.get("Content-Type") || "text/plain",
          "Access-Control-Allow-Origin": "*",
        },
      });
    } catch (e) {
      return new Response(`Fetch error: ${e.message}\nTarget: ${subUrl}`, {
        status: 502,
      });
    }
  },
};
