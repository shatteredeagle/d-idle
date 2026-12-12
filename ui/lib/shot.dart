// In-app screenshot: the window's own render tree to a PNG (no screen capture, so nothing else on the desktop is read).
import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';

import 'state/live_model.dart';

final shotKey = GlobalKey();

Future<void> shoot(String path) async {
  final b = shotKey.currentContext!.findRenderObject() as RenderRepaintBoundary;
  final img = await b.toImage(
    pixelRatio: ui.PlatformDispatcher.instance.views.first.devicePixelRatio,
  );
  final data = await img.toByteData(format: ui.ImageByteFormat.png);
  await File(path).writeAsBytes(data!.buffer.asUint8List());
  stdout.writeln('SHOT $path ${img.width}x${img.height}');
}

/// Waits for the first hero, lets two frames paint, shoots and quits.
void shootWhenReady(LiveModel m, String path) {
  void check() async {
    if (m.hero == null) return;
    m.removeListener(check);
    await WidgetsBinding.instance.endOfFrame;
    await WidgetsBinding.instance.endOfFrame;
    await shoot(path);
    exit(0);
  }

  m.addListener(check);
}
