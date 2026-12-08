# UI wireframe decisions, 2026-12-06

> status: owner decisions (popup answers, 2026-12-06) on the five open questions of [the wireframe design note](ui-inspiration-wireframe-2026-12-06.html). The page itself is unchanged. Related review: [player-questions-review-2026-12-05](player-questions-review-2026-12-05.md).

## Owner decisions, 2026-12-06

1. **Live page counter row.** The Live page carries a permanent row of counters: session time, town trips, close calls and deaths. It is the same row for softcore and hardcore. In hardcore a death ends the hero and shows on the Hall page. Reason: a fixed row answers "is it fine" in two seconds and puts failures in view on a bad day. Screen changed: Live (and Hall for hardcore deaths).

2. **"I would have done otherwise" tap is held.** The tap on feed lines is not in the first version. It may return in a later version. Reason: players could expect the tap to teach the hero, and it changes nothing in play, so it adds a promise the app does not keep yet. Screen changed: Live (the feed lines lose the tap).

3. **Journey names finished and current quests only.** Finished quests and the current one show by name. The rest show as empty boxes with a count, and there is no list of unreached quests. Reason: a full list tells a newcomer what is coming before they get there. Screen changed: Journey (the quest checklist).

4. **No reports outside the app at launch.** There is no phone push and no Discord message at launch. If added later it is an earned unlock and sends only "something is waiting", never loot details. Reason: the app is the one place where the hero's reasons are shown, and an outside message would pull the player in without them. Screen changed: none at launch; a later setting on the earned-unlock ladder (Journey) if it ships.

5. **Plan card at setup.** The card shows the plan name, a one-line play style in neutral words (for example "fights from range") and the proof line. It has no ratings, no comparisons and no difficulty tags. Reason: the player picks before they know the game, and anything about strength is advice, so the card shows only how far the plan is proven. Screen changed: Setup (plan choice).
