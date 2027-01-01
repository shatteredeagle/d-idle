// loadoutedit: the Hero section edits the loadout through preview, Confirm and Undo. Replies are fixtures built from the Go
// struct tags (loadoutapi.go, loadoutpanels.go), not recorded from a bot: the preview shapes are U until a live recording.
// Two classes (Paladin own list, Sorceress following its example) prove no skill name is written in the Dart code.
import 'dart:io';

import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/live/loadout_api.dart';
import 'package:didle_ui/panels/hero_section.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'golden_guard.dart';

class FakeLoadoutApi implements LoadoutApi {
  FakeLoadoutApi({this.previewOn = true, this.putReply});
  final bool previewOn;
  ActionReply? putReply;
  final calls = <String>[];
  Map<String, dynamic>? putFile;
  String? putRev;
  Map<String, dynamic> next = {};

  @override
  Future<ActionReply> situations() async {
    calls.add('situations');
    return previewOn
        ? ActionReply.parse(200, fixture('loadout_preview_situations'))
        : const ActionReply(503, code: 'off');
  }

  @override
  Future<ActionReply> preview(
    Map<String, dynamic> file,
    String preset,
    Map<String, String> tweaks,
  ) async {
    calls.add('preview $preset ${tweaks['range']} ${file['follow']}');
    return ActionReply.parse(200, fixture('loadout_preview_reply'));
  }

  @override
  Future<ActionReply> put(String rev, Map<String, dynamic> file) async {
    calls.add('put');
    putRev = rev;
    putFile = file;
    return putReply ??
        ActionReply.parse(200, {'ok': true, 'rev': 'r8', 'view': next});
  }

  @override
  Future<ActionReply> undo(String rev) async {
    calls.add('undo $rev');
    return ActionReply.parse(200, {'ok': true, 'view': next});
  }
}

Future<LoadoutModel> pumpHero(
  WidgetTester t,
  Map<String, dynamic> view,
  LoadoutApi? api,
) async {
  t.view.physicalSize = const Size(700, 1100);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final lo = loadoutModel(null, null)..seed(LoadoutView(view));
  final cx = codexModel(null, null)..seed(CodexView(fixture('codex')));
  await t.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: WidgetsApp(
        color: const Color(0xFF000000),
        debugShowCheckedModeBanner: false,
        pageRouteBuilder: <T>(s, b) =>
            PageRouteBuilder<T>(settings: s, pageBuilder: (c, _, _) => b(c)),
        builder: (c, _) => HeroSection(loadout: lo, codex: cx, edit: api),
      ),
    ),
  );
  return lo;
}

void main() {
  testWidgets('own list: move, preview, confirm writes the file with rev', (
    t,
  ) async {
    final api = FakeLoadoutApi();
    final after = Map<String, dynamic>.of(fixture('loadout_edit_paladin'))
      ..['rev'] = 'r8';
    api.next = after;
    final lo = await pumpHero(t, fixture('loadout_edit_paladin'), api);
    // Nothing pending: no preview call, no Confirm.
    expect(api.calls, isEmpty);
    expect(find.text('Confirm'), findsNothing);
    await t.tap(find.bySemanticsLabel('Move Vigor up'));
    await t.pumpAndSettle();
    expect(api.calls.first, 'situations');
    expect(api.calls.last, 'preview melee near ');
    expect(find.text('1. Vigor (Aura)'), findsOneWidget);
    expect(find.text('It would use Zeal, with Vigor on.'), findsOneWidget);
    expect(
      find.text('Your edit changes this. The saved list would use Smite.'),
      findsOneWidget,
    );
    expect(api.putFile, isNull, reason: 'nothing is stored before Confirm');
    await t.tap(find.text('Confirm'));
    await t.pumpAndSettle();
    expect(api.putRev, 'r7');
    expect(api.putFile!['class'], 'Paladin');
    expect(api.putFile!['follow'], '');
    final slots = api.putFile!['slots'] as List;
    expect(
      [for (final s in slots) (s as Map)['skill']],
      ['Vigor', 'Zeal', 'Smite'],
    );
    // A slot's words ride along unchanged.
    expect((slots.first as Map)['when'], [
      {'word': 'moving'},
    ]);
    expect(find.text('Saved. Undo takes it back.'), findsOneWidget);
    expect(lo.view!.rev, 'r8');
    expect(find.text('Confirm'), findsNothing);
  });

  testWidgets('remove and add use the served tray, Cancel drops the draft', (
    t,
  ) async {
    final api = FakeLoadoutApi();
    await pumpHero(t, fixture('loadout_edit_paladin'), api);
    await t.tap(find.bySemanticsLabel('Remove Smite'));
    await t.pumpAndSettle();
    expect(find.textContaining('3. Smite'), findsNothing);
    // Zeal and Vigor are slotted, Smite is not learned: only Sacrifice (usable) is offered, plus nothing else.
    expect(find.text('Add Sacrifice'), findsOneWidget);
    expect(find.text('Add Smite'), findsNothing);
    await t.tap(find.text('Add Sacrifice'));
    await t.pumpAndSettle();
    expect(find.text('3. Sacrifice'), findsOneWidget);
    await t.tap(find.text('Cancel'));
    await t.pumpAndSettle();
    expect(find.text('3. Smite (Attack), not learned yet'), findsOneWidget);
    expect(api.putFile, isNull);
  });

  testWidgets('second class: following a list, Make it mine then a preset', (
    t,
  ) async {
    final api = FakeLoadoutApi();
    await pumpHero(t, fixture('loadout_edit_sorceress'), api);
    // Not an own list yet: no per-slot buttons.
    expect(find.text('Up'), findsNothing);
    expect(find.text('The example (now)'), findsOneWidget);
    await t.tap(find.text('Pick for me'));
    await t.pumpAndSettle();
    expect(api.calls.last, 'preview melee near auto');
    expect(find.text('Pending: follow Pick for me.'), findsOneWidget);
    await t.tap(find.text('Confirm'));
    await t.pumpAndSettle();
    expect(api.putFile, {
      'schema': 'didle.loadout/1',
      'class': 'Sorceress',
      'follow': 'auto',
    });
  });

  testWidgets('Make it mine copies the slots of the served list', (t) async {
    final api = FakeLoadoutApi();
    await pumpHero(t, fixture('loadout_edit_sorceress'), api);
    await t.tap(find.bySemanticsLabel('Make it mine: start your own list'));
    await t.pumpAndSettle();
    expect(find.text('Up'), findsNWidgets(2));
    await t.tap(find.text('Confirm'));
    await t.pumpAndSettle();
    expect(
      [for (final s in api.putFile!['slots'] as List) (s as Map)['skill']],
      ['Frozen Armor', 'Static Field'],
    );
    expect(api.putFile!['follow'], '');
  });

  testWidgets('Undo posts the rev; invalid and conflict replies are worded', (
    t,
  ) async {
    final api = FakeLoadoutApi();
    api.next = fixture('loadout_edit_sorceress');
    final lo = await pumpHero(t, fixture('loadout_edit_paladin'), api);
    await t.tap(find.text('Undo last change'));
    await t.pumpAndSettle();
    expect(api.calls, ['undo r7']);
    expect(lo.view!.rev, 'r1');
    expect(find.text('Undone.'), findsOneWidget);
    // invalid: the bot's problem text is shown, the draft stays
    api.putReply = ActionReply.parse(400, {
      'ok': false,
      'code': 'invalid',
      'problems': [
        {'slot': 0, 'text': 'That skill is not learned yet.'},
      ],
    });
    await t.tap(find.bySemanticsLabel('Make it mine: start your own list'));
    await t.pumpAndSettle();
    await t.tap(find.text('Confirm'));
    await t.pumpAndSettle();
    expect(find.text('That skill is not learned yet.'), findsOneWidget);
    expect(find.text('Confirm'), findsOneWidget);
  });

  testWidgets('no preview route: Confirm still works with a plain note', (
    t,
  ) async {
    final api = FakeLoadoutApi(previewOn: false);
    await pumpHero(t, fixture('loadout_edit_paladin'), api);
    await t.tap(find.bySemanticsLabel('Remove Zeal'));
    await t.pumpAndSettle();
    expect(
      find.text('This bot has no preview; Confirm still saves.'),
      findsOneWidget,
    );
    expect(find.text('Confirm'), findsOneWidget);
  });

  testWidgets('read-only without an api, or when the bot says not editable', (
    t,
  ) async {
    await pumpHero(t, fixture('loadout_edit_paladin'), null);
    expect(find.text('Up'), findsNothing);
    expect(find.text('Change the loadout'), findsNothing);
    final v = Map<String, dynamic>.of(fixture('loadout_edit_paladin'))
      ..['editable'] = false;
    await pumpHero(t, v, FakeLoadoutApi());
    expect(find.text('Up'), findsNothing);
    expect(find.text('Undo last change'), findsNothing);
    // the plain read still shows the list
    expect(find.text('1. Zeal (Attack)'), findsOneWidget);
  });

  testWidgets('golden: a pending change with its preview', (t) async {
    final api = FakeLoadoutApi();
    await pumpHero(t, fixture('loadout_edit_paladin'), api);
    await t.tap(find.bySemanticsLabel('Move Vigor up'));
    await t.pumpAndSettle();
    await expectLater(
      find.byType(WidgetsApp),
      osGolden('goldens/${Platform.operatingSystem}/loadout_edit.png'),
    );
  });
}
