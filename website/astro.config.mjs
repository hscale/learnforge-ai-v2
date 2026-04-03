import node from "@astrojs/node";
import react from "@astrojs/react";
import { defineConfig } from "astro/config";
import emdash, { local } from "emdash/astro";
import { sqlite } from "emdash/db";

export default defineConfig({
	site: "https://isobpms.com",
	output: "server",
	security: {
		allowedDomains: [
			{ hostname: "isobpms.com", protocol: "https" },
			{ hostname: "www.isobpms.com", protocol: "https" },
		],
	},
	adapter: node({
		mode: "standalone",
	}),
	server: {
		port: 4000,
		host: "0.0.0.0",
	},
	image: {
		layout: "constrained",
		responsiveStyles: true,
	},
	integrations: [
		react(),
		emdash({
			database: sqlite({ url: "file:./data.db" }),
			storage: local({
				directory: "./uploads",
				baseUrl: "/_emdash/api/media/file",
			}),
		}),
	],
	devToolbar: { enabled: false },
});
