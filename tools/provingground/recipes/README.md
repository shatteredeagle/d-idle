# Night recipes (card tsrecipe; plan docs/research/test-scope-plan-2026-12-25.md sections 3.3, 3.4)

One JSON file per night, checked before the window with
`python3 -I tools/provingground/recipecheck.py check RECIPE [--ledger FILE ...] [--tree DIR] [--arms F] [--scenarios D]`
(offline dry-run, no game, no slot; exit 0 = night accepted, 1 = refused). `report` prints only the spent-seed table.

Top level: `version` (didle.recipe/1), `night`, `pin` (one commit for every arm), `window_min`, `pace` (virtual per wall
minute, default 10 = the busy-night pace), `slots` (default 12), `groups`.
Group: `id`, `kind` (`control` = pin with shipped defaults, `dark` = pin plus exactly one `knob`), `class`, `row`, `arm`
(a line of arms.txt), `seeds` (a count, or an explicit list), `cap_virtual_min`, `stop_at_read` (virtual minute of the
deciding read, <= cap), `sentinels` (arms that run on past the read, 1..seeds), optional `start` (`fresh`, default, or
`earned-save` for S2 rows). A dark group names its shared `control` group (same class and row). A `pin` key inside a group
is a mixed pin and refuses the night.
Refusals: mixed pins; knob not declared (knobs3way.sh check) or arm missing or not carrying the group's one knob; seeds
unregistered, spent in a ledger for that row, repeated across groups, or more wanted than unspent; fresh cap above
window x pace or 6000 virtual minutes or more (start from an earned save, S2); register absent from the pin's checkout
(verdict UNVERIFIED). A ledger line is a JSON object with `scenario` and `seed`.
