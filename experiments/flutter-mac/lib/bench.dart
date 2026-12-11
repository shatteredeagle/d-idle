// Release-mode measurement: first-frame time and vault scroll frame timings, printed to stdout, then exit.
// Built only when --dart-define=BENCH=vault is passed.
import 'dart:io';

import 'dart:ui' as ui;

import 'package:flutter/rendering.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter/widgets.dart';

void runBench(Stopwatch sinceMain) {
  final timings = <FrameTiming>[];
  var first = true;
  SchedulerBinding.instance.addPostFrameCallback((_) {
    if (first) {
      first = false;
      stdout.writeln('BENCH first_frame_ms=${sinceMain.elapsedMilliseconds} epoch_ms=${DateTime.now().millisecondsSinceEpoch}');
    }
  });
  if (Platform.environment['BENCH_IDLE'] == '1') return; // steady-state runs: stay up, measured from outside
  Future<void>.delayed(const Duration(seconds: 2), () async {
    ScrollableState? grid;
    void walk(Element e) {
      if (e is StatefulElement && e.state is ScrollableState) grid ??= e.state as ScrollableState;
      e.visitChildren(walk);
    }

    WidgetsBinding.instance.rootElement!.visitChildren(walk);
    final pos = grid!.position;
    SchedulerBinding.instance.addTimingsCallback(timings.addAll);
    final sw = Stopwatch()..start();
    // scripted scroll: 5 s linear down the 2000-cell grid (about 2.3 viewport heights per second)
    await pos.animateTo(pos.maxScrollExtent, duration: const Duration(seconds: 5), curve: Curves.linear);
    await Future<void>.delayed(const Duration(milliseconds: 500));
    final secs = sw.elapsedMilliseconds / 1000;
    List<int> pct(List<int> v) {
      v.sort();
      return [v[v.length ~/ 2], v[(v.length * 0.95).floor()], v[(v.length * 0.99).floor()], v.last];
    }

    final build = pct([for (final t in timings) t.buildDuration.inMicroseconds]);
    final raster = pct([for (final t in timings) t.rasterDuration.inMicroseconds]);
    final total = pct([for (final t in timings) t.totalSpan.inMicroseconds]);
    final over = timings.where((t) => t.totalSpan.inMicroseconds > 16667).length;
    stdout.writeln(
      'BENCH scroll frames=${timings.length} fps=${(timings.length / secs).toStringAsFixed(1)} '
      'build_us p50/p95/p99/max=${build.join('/')} raster_us p50/p95/p99/max=${raster.join('/')} total_us p50/p95/p99/max=${total.join('/')} over16.7ms=$over rss_mb=${ProcessInfo.currentRss ~/ (1 << 20)}',
    );
    exit(0);
  });
}

/// Captures the real window's layer tree (release engine, Impeller) to a PNG: BENCH=shot-live|shot-vault|shot-quests.
final shotKey = GlobalKey();

void runShot(String out) {
  Future<void>.delayed(const Duration(seconds: 3), () async {
    final b = shotKey.currentContext!.findRenderObject() as RenderRepaintBoundary;
    final img = await b.toImage(pixelRatio: double.parse(Platform.environment['SHOT_RATIO'] ?? '1'));
    final bytes = await img.toByteData(format: ui.ImageByteFormat.png);
    File(out).writeAsBytesSync(bytes!.buffer.asUint8List());
    stdout.writeln('SHOT $out ${img.width}x${img.height} dpr=${ui.PlatformDispatcher.instance.views.first.devicePixelRatio}');
    exit(0);
  });
}

