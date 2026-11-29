// Vault shop page helpers (card shopui, TestVaultShopUIJS): the affinity tier a shape needs, compared case by case with the
// placer's NeedTier (cases.json, written by the Go test); the currency slot rows; the filter's PUT body; refusal texts.
// Prints {"fails":[...]}.
import { readFileSync } from 'fs';
import { needTier, slotRows, filterBody, refusal, offerTitle } from './vault-shop.mjs';
const T = JSON.parse(readFileSync(new URL('./vault.json', import.meta.url), 'utf8'));
const C = JSON.parse(readFileSync(new URL('./cases.json', import.meta.url), 'utf8'));
const fails = [];
const ok = (c, m) => { if (!c) fails.push(m); };
const eq = (a, b, m) => ok(JSON.stringify(a) === JSON.stringify(b), m + ': ' + JSON.stringify(a));

for (const c of C.cases) eq(needTier(c.aff, C.grid), c.want, 'needTier ' + c.name);
eq(needTier(null, C.grid), 0, 'no affinity');

const gemTab = { id: 'gems', kind: 'gems', grid: false, cap: 30, places: [
  { code: 'gcs', key: 'gems', ids: ['a', 'b', 'c'] }, { code: 'gfs', key: 'gems', ids: ['d'] }, { code: 'gcr', key: 'gemr', ids: ['e'] }] };
const names = { a: 'Chipped Sapphire', d: 'Flawed Sapphire', e: 'Chipped Ruby' };
const rows = slotRows(gemTab, (id) => names[id]);
eq(rows.map((r) => [r.key, r.n, r.cap, r.slots.length]), [['gems', 4, 30, 2], ['gemr', 1, 30, 1]], 'slots grouped by cap key');
eq(rows[0].slots.map((s) => s.name + ' ' + s.n), ['Chipped Sapphire 3', 'Flawed Sapphire 1'], 'named slots with counts');
ok(slotRows({ cap: 2, places: [{ code: 'r01', ids: ['x', 'y'] }] }, () => '')[0].full, 'a key at its cap is full');

eq(filterBody(4, { on: true, grid: { weapons: ['magic'] }, gems: {}, always: 'El Rune\n  \nTal Rune ', never: '' }),
  { seq: 4, filter: { v: 1, on: true, grid: { weapons: ['magic'] }, gems: {}, always: ['El Rune', 'Tal Rune'], never: [] } }, 'filter body');
const fb = JSON.stringify(filterBody(1, { on: false }));
for (const f of ['affix', 'usab', 'level', 'count', 'hint']) ok(!fb.includes(f), 'no ' + f + ' field in the filter body');

ok(refusal('reserve', 'costs 9 gold; the stash holds 10 but keeps 5', T).startsWith('costs 9'), 'a number-carrying refusal keeps the server sentence');
ok(refusal('locked', 'x', T) === T.shop.refusals.locked, 'a typed refusal has the page text');
ok(refusal('nope', 'the raw sentence', T) === 'the raw sentence', 'an unknown code shows the server sentence');
const tn = (id) => ({ t1: 'Tab 1', gems: 'Gems' })[id] || id;
eq([offerTitle({ buy: 'tab' }, tn, T), offerTitle({ buy: 'affinity', tab: 't1', tier: 1 }, tn, T), offerTitle({ buy: 'currency', currency: 'runes' }, tn, T), offerTitle({ buy: 'cap', tab: 'gems', tier: 2 }, tn, T)],
  ['One more grid tab', 'Tab 1: affinity tier 1 (by rarity)', 'Rune tab', 'Gems tab: cap tier 2'], 'offer titles');
console.log(JSON.stringify({ fails }));
