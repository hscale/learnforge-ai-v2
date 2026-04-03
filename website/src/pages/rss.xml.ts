import type { APIRoute } from "astro";
import { getEmDashCollection } from "emdash";

function escapeXml(str: string): string {
	return str
		.replace(/&/g, "&amp;")
		.replace(/</g, "&lt;")
		.replace(/>/g, "&gt;")
		.replace(/"/g, "&quot;")
		.replace(/'/g, "&apos;");
}

export const GET: APIRoute = async ({ site }) => {
	const siteUrl = site?.toString() || "https://isobpms.com";
	const { entries: posts } = await getEmDashCollection("posts", {
		sort: [{ field: "published_at", direction: "desc" }],
		limit: 20,
	});

	const items = (posts || [])
		.map((post: any) => {
			const pubDate = post.data.published_at
				? new Date(post.data.published_at).toUTCString()
				: new Date().toUTCString();
			const link = `${siteUrl.replace(/\/$/, "")}/posts/${post.slug}`;
			return `    <item>
      <title>${escapeXml(post.data.title || "")}</title>
      <link>${escapeXml(link)}</link>
      <guid isPermaLink="true">${escapeXml(link)}</guid>
      <pubDate>${pubDate}</pubDate>
      ${post.data.excerpt ? `<description>${escapeXml(post.data.excerpt)}</description>` : ""}
    </item>`;
		})
		.join("\n");

	const xml = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
  <channel>
    <title>ISO BPMS Blog</title>
    <link>${escapeXml(siteUrl)}</link>
    <description>Insights on business process management, workflow automation, and building better systems.</description>
    <language>en</language>
    <atom:link href="${escapeXml(siteUrl.replace(/\/$/, ""))}/rss.xml" rel="self" type="application/rss+xml" />
${items}
  </channel>
</rss>`;

	return new Response(xml, {
		headers: {
			"Content-Type": "application/rss+xml; charset=utf-8",
			"Cache-Control": "public, max-age=3600",
		},
	});
};
