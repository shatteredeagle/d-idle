// Vault cube page helpers (card cubeui, TestVaultCubeUIJS): when the panel shows, what the open tab offers, the reply
// sentences. Prints {"fails":[...]}.
import { readFileSync } from 'fs';
import { shown, pickRows, replyText } from './vault-cube.mjs';
const T = JSON.parse(readFileSync(new URL('./vault.json', import.meta.url), 'utf8'));
const fails = [];
const ok = (c, m) => { if (!c) fails.push(m); };
const eq = (a, b, m) => ok(JSON.stringify(a) === JSON.stringify(b), m + ': ' + JSON.stringify(a));

ok(!shown(null), 'no answer: hidden');
ok(!shown({ owned: false, code: 'nocube' }), 'before the cube: hidden');
ok(!shown({ owned: true, code: 'tabs_off' }), 'tabs off: hidden');
ok(shown({ owned: true }), 'owned: shown');
ok(shown({ owned: true, code: 'measured' }), 'measured: shown with the reason');

const items = [
  { id: 'a', code: 'gcv', name: 'Chipped Sapphire', state: 'recorded' }, { id: 'b', code: 'gcv', name: 'Chipped Sapphire', state: 'recorded' },
  { id: 'c', code: 'gcv', name: 'Chipped Sapphire', state: 'recorded' }, { id: 'd', code: 'gcv', name: 'Chipped Sapphire', state: 'recorded', keep: 'queued' },
  { id: 'e', code: 'cap', name: 'Cap', state: 'recorded' }, { id: 'f', code: 'rin', name: 'Ring', state: 'recorded', pin: true }];
const tab = { id: 'gems', places: [{ code: 'gcv', ids: ['a', 'b', 'c', 'd'] }, { code: 'cap', ids: ['e'] }, { code: 'rin', ids: ['f'] }] };
eq(pickRows(tab, items, []).map((r) => [r.name, r.ids]), [['Chipped Sapphire', ['a', 'b', 'c']], ['Cap', ['e']]], 'a stack offers its idle units, pinned and queued left out');
eq(pickRows(tab, items, ['a', 'e']).map((r) => [r.name, r.ids]), [['Chipped Sapphire', ['b', 'c']]], 'units in the cube are not offered again');
eq(pickRows(null, items.slice(4, 5), []).map((r) => r.key), ['e'], 'the All list: one row per loaded item');

const tn = (id) => ({ gems: 'Gems', shelf: 'the shelf' })[id] || id;
const made = replyText({ ok: true, order: { out: [{ code: 'gfv', name: 'Flawed Sapphire' }], where: ['gems'] } }, T, tn);
eq([made.level, made.text], ['good', 'The cube made Flawed Sapphire (in Gems).'], 'a recorded result');
eq(replyText({ ok: false, code: 'cannot_yet', error: 'The cube cannot do this one yet' }, T, tn).text, 'The cube cannot do this one yet', 'the honest random-recipe answer');
eq(replyText({ ok: false, code: 'norecipe', error: 'Nothing happens' }, T, tn).text, 'Nothing happens.', 'no recipe, as in the game');
eq(replyText({ ok: false, code: 'nocube', error: 'x' }, T, tn).text, T.cube.refusals.nocube, 'a typed refusal in the page words');
ok(replyText({ ok: false, code: 'input', error: 'the Ring is pinned: unpin it to cube it' }, T, tn).text.includes('pinned'), 'an input refusal keeps the server sentence (it names the item)');
eq(replyText(null, T, tn).text, T.noAnswer, 'no answer');
console.log(JSON.stringify({ fails }));
