// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

function normalizeForLink(s: string): string {
	return s
		.normalize('NFKC')
		.replace(/[\r\n\t]/g, ' ')
		.replace(/[\p{Cf}\p{Cc}]/gu, '')
		.toLowerCase();
}

function deobfuscateLinks(s: string): string {
	for (const [from, to] of WORD_REPLACERS) {
		s = s.split(from).join(to);
	}
	s = s.replace(/([a-z0-9])\s*\.\s*([a-z0-9])/g, '$1.$2');
	s = s.replace(/([a-z0-9])\s*@\s*([a-z0-9])/g, '$1@$2');
	return s;
}

const WORD_REPLACERS: [string, string][] = [
	['[.]', '.'], ['(.)', '.'], ['{.}', '.'], ['<.>', '.'],
	['[dot]', '.'], ['(dot)', '.'], ['{dot}', '.'], [' dot ', '.'], [' d0t ', '.'],
	['[point]', '.'], ['(point)', '.'],
	['[punkt]', '.'],
	['[at]', '@'], ['(at)', '@'], ['{at}', '@'], [' arobase ', '@'],
	['hxxps', 'https'], ['hxxp', 'http'],
	['httpx', 'http'], ['h**p', 'http']
];

const CURATED_TLDS = [
	'com', 'net', 'org', 'edu', 'gov', 'mil', 'int', 'info', 'biz', 'name',
	'pro', 'aero', 'coop', 'jobs', 'travel', 'asia', 'cat', 'tel',
	'xxx', 'post', 'arpa',
	'app', 'dev', 'page', 'web', 'site', 'online', 'store', 'shop', 'tech',
	'xyz', 'club', 'live', 'blog', 'cloud', 'space', 'world', 'life', 'link',
	'click', 'top', 'vip', 'win', 'icu', 'fun', 'run', 'today', 'news',
	'media', 'email', 'network', 'digital', 'design', 'studio', 'agency',
	'solutions', 'services', 'group', 'team', 'work', 'zone', 'wtf', 'lol',
	'ninja', 'guru', 'host', 'website', 'press', 'wiki', 'download', 'stream',
	'chat', 'social', 'fans', 'art', 'games', 'game', 'video', 'tube', 'photo',
	'pics', 'gallery', 'plus', 'now', 'one', 'ltd', 'inc', 'llc', 'corp',
	'company', 'center', 'city', 'land', 'house', 'homes', 'rent', 'sale',
	'deals', 'shopping', 'market', 'money', 'cash', 'fund', 'finance', 'bank',
	'trade', 'exchange', 'capital', 'gold', 'wang', 'xin', 'ink', 'pub',
	'xn--[a-z0-9]{2,}'
].join('|');

const reScheme = /\b(?:https?|ftps?|sftp|ssh|wss?|mailto|tel|sms|magnet|steam|ircs?|xmpp):/i;
const reAuthy = /[a-z][a-z0-9+.\-]{0,30}:\/\//i;
const reProtoRl = /(?:^|[^a-z0-9+.\-/])\/\/[a-z0-9]/i;
const reDataURI = /\bdata:\s*(?:[a-z]+\/|;base64)/i;
const reScript = /\b(?:java|vb)script\s*:/i;
const reWWW = /\bwww\d{0,3}\.[a-z0-9-]/i;
const reTLD2 = /\b[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.[a-z]{2}\b/i;
const reTLDCur = new RegExp('\\b(?:[a-z0-9-]+\\.)+(?:' + CURATED_TLDS + ')\\b', 'i');
const reTLDPath = /\b[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9-]{1,63})*\.[a-z]{2,63}(?::\d{1,5})?[/?#]/i;
const reIPv4 = /\b(?:(?:25[0-5]|2[0-4][0-9]|1?[0-9]?[0-9])\.){3}(?:25[0-5]|2[0-4][0-9]|1?[0-9]?[0-9])\b/;
const reIPv6 = /\[[0-9a-f]{0,4}(?::[0-9a-f]{0,4}){2,7}\]/i;

const LINK_PATTERNS = [
	reScheme, reAuthy, reProtoRl, reDataURI, reScript,
	reWWW, reTLD2, reTLDCur, reTLDPath, reIPv4, reIPv6
];

const STRONG_PATTERNS = [
	reScheme, reAuthy, reProtoRl, reDataURI, reScript,
	reWWW, reTLDCur, reIPv4
];

// Anchoring both checks prevents retrying a match at each character. Segments
// are disjoint, so their total length is bounded by the input length.
const emailLocalEnd = /[a-z0-9._%+\-]$/i;
const emailDomain = /^[a-z0-9-]+(?:\.[a-z0-9-]+)*\.[a-z]{2,}/i;

function containsEmail(s: string): boolean {
	const segments = s.split('@');
	for (let i = 1; i < segments.length; i++) {
		if (!emailLocalEnd.test(segments[i - 1])) continue;
		if (emailDomain.test(segments[i])) return true;
	}
	return false;
}

class LinkText {
	private readonly normalized: string;
	private readonly deobfuscated: string;
	private readonly despaced: string;

	constructor(raw: string) {
		this.normalized = normalizeForLink(raw);
		this.deobfuscated = deobfuscateLinks(this.normalized);
		this.despaced = this.deobfuscated.replace(/\s+/g, '');
	}

	private hasEmail(): boolean {
		return [this.normalized, this.deobfuscated, this.despaced].some(containsEmail);
	}

	private hasPattern(): boolean {
		if (LINK_PATTERNS.some((pattern) => pattern.test(this.normalized))) return true;
		if (LINK_PATTERNS.some((pattern) => pattern.test(this.deobfuscated))) return true;
		return STRONG_PATTERNS.some((pattern) => pattern.test(this.despaced));
	}

	containsLink(): boolean {
		return this.hasEmail() || this.hasPattern();
	}
}

export function containsLink(s: string): boolean {
	if (!s) return false;
	return new LinkText(s).containsLink();
}

export const COUNTER_NAME_MAX = 64;
export const QUOTE_TEXT_MAX = 450;

export function normalizeCounterName(raw: unknown): string {
	return String(raw ?? '')
		.trim()
		.replace(/^!/, '')
		.toLowerCase()
		.slice(0, COUNTER_NAME_MAX);
}

export { MAX_COUNTER_VALUE, parseCounterValue, isCounterValue, formatCounterValue } from './counter-value';

export function clampInt(raw: unknown, min: number, max: number, dflt: number): number {
	const n = Math.trunc(Number(raw));
	if (!Number.isFinite(n)) return dflt;
	return Math.min(max, Math.max(min, n));
}

export { parsePointValue, readPointBalance, formatPointValue } from './point-value';
