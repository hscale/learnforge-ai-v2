import type { PortableTextBlock } from "emdash";

export function extractText(blocks?: PortableTextBlock[]): string {
	if (!blocks) return "";
	return blocks
		.filter((b: any) => b._type === "block")
		.map((b: any) =>
			(b.children || [])
				.filter((c: any) => c._type === "span")
				.map((c: any) => c.text || "")
				.join(""),
		)
		.join(" ");
}

export function getReadingTime(content?: PortableTextBlock[]): number {
	const text = extractText(content);
	const words = text.split(/\s+/).filter(Boolean).length;
	return Math.max(1, Math.ceil(words / 200));
}

export function formatReadingTime(minutes: number): string {
	return `${minutes} min read`;
}
