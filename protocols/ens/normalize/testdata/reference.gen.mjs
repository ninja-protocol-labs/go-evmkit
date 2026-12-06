// Generates reference.json.gz from @adraffy/ens-normalize 1.11.1: node reference.gen.mjs <dir with node_modules> ../data/spec.json.gz reference.json.gz
import {createRequire} from 'node:module';
import {readFileSync, writeFileSync} from 'node:fs';
import {gzipSync, gunzipSync} from 'node:zlib';
const require = createRequire(process.argv[2] + '/');
const {ens_normalize, ens_beautify, ens_emoji} = require('@adraffy/ens-normalize');
const spec = JSON.parse(gunzipSync(readFileSync(process.argv[3])));
const out = process.argv[4];

function category(msg) {
	msg = msg.replace(/^Invalid label "[^]*?"‎: /, '');
	const rules = [
		['disallowed character', 'disallowed'],
		['illegal mixture', 'mixture'],
		['illegal placement: leading combining mark', 'cm'],
		['illegal placement: emoji + combining mark', 'cm'],
		['illegal placement', 'fenced'],
		['underscore allowed only at start', 'underscore'],
		['invalid label extension', 'extension'],
		['whole-script confusable', 'confusable'],
		['duplicate non-spacing marks', 'nsm-duplicate'],
		['excessive non-spacing marks', 'nsm-excessive'],
		['empty label', 'empty'],
	];
	for (const [prefix, name] of rules) if (msg.startsWith(prefix)) return name;
	throw new Error('unknown error: ' + msg);
}
function run(fn, s) {
	try { return fn(s); } catch (e) { return '!' + category(e.message); }
}

const singles = [];
let disallowed = 0;
for (let cp = 0; cp <= 0x10FFFF; cp++) {
	if (cp >= 0xD800 && cp <= 0xDFFF) continue;
	const r = run(ens_normalize, String.fromCodePoint(cp));
	if (r === '!disallowed') { disallowed++; continue; }
	singles.push([cp, r]);
}

let seed = 0x5eed;
const rand = n => { seed ^= seed << 13; seed ^= seed >>> 17; seed ^= seed << 5; seed >>>= 0; return seed % n; };
const pick = a => a[rand(a.length)];
const pools = [];
for (const g of spec.groups) pools.push([...g.primary, ...g.secondary].slice(0, 400));
const special = [
	spec.cm.slice(0, 300), spec.nsm, spec.fenced.map(x => x[0]), spec.ignored, spec.mapped.map(x => x[0]).slice(0, 2000),
	spec.wholes.flatMap(w => [...w.valid, ...w.confused]),
	[0x2E, 0x5F, 0x2D, 0x200D, 0xFE0F, 0xFE0E, 0x3BE, 0x39E, 0x61, 0x30],
];
const emoji = ens_emoji();
const strings = new Set();
while (strings.size < 40000) {
	const len = 1 + rand(8);
	const home = pick(pools);
	let cps = [];
	for (let i = 0; i < len; i++) {
		const k = rand(10);
		if (k < 5) cps.push(pick(home));
		else if (k < 6) cps.push(pick(pick(pools)));
		else if (k < 9) cps.push(pick(pick(special)));
		else cps.push(...pick(emoji).filter(cp => rand(3) || cp !== 0xFE0F));
	}
	strings.add(String.fromCodePoint(...cps));
}
const mixed = [...strings].map(s => [s, run(ens_normalize, s), run(ens_beautify, s)]);

writeFileSync(out, gzipSync(JSON.stringify({version: '1.11.1', disallowed, singles, mixed}), {level: 9}));
const count = r => r.reduce((m, x) => (m[x] = (m[x] || 0) + 1, m), {});
console.log('singles', singles.length, 'disallowed', disallowed, count(singles.map(x => x[1].startsWith('!') ? x[1] : 'ok')));
console.log('mixed', mixed.length, count(mixed.map(x => x[1].startsWith('!') ? x[1] : 'ok')));
