// IDEA 3: the live game feed. The web UI shows GET /stream (multipart/x-mixed-replace MJPEG, `?fps=N` 1..30, internal/watch/video.go) in an <img>.
// Flutter has no widget for that, so this reads the stream with dart:io, splits the parts, decodes each JPEG in the engine and paints the
// newest decoded frame. No engine change is needed for MJPEG; the lossless /stream.pfeed (palfeed) would need its own decoder (not built).
import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';

import 'theme.dart';

class FeedStats {
  int parts = 0, decoded = 0, dropped = 0, bytes = 0;
  double get mb => bytes / 1048576;
}

class MjpegFeed {
  MjpegFeed(this.url, {this.fps = 30});
  final String url;
  final int fps;
  final frame = ValueNotifier<ui.Image?>(null);
  final stats = FeedStats();
  HttpClient? _http;
  bool _run = false, _busy = false;

  Future<void> start() async {
    if (_run) return;
    _run = true;
    while (_run) {
      try {
        _http = HttpClient()..connectionTimeout = const Duration(seconds: 3);
        final rq = await _http!.getUrl(Uri.parse('$url/stream?fps=$fps'));
        final rs = await rq.close();
        final buf = BytesBuilder(copy: false);
        var acc = Uint8List(0);
        await for (final chunk in rs) {
          if (!_run) break;
          stats.bytes += chunk.length;
          acc = acc.isEmpty ? Uint8List.fromList(chunk) : (Uint8List(acc.length + chunk.length)..setAll(0, acc)..setAll(acc.length, chunk));
          acc = _parts(acc);
        }
        buf.clear();
      } catch (_) {}
      _http?.close(force: true);
      if (_run) await Future<void>.delayed(const Duration(seconds: 1));
    }
  }

  static final _crlf2 = Uint8List.fromList([13, 10, 13, 10]);

  /// Takes every complete part off the front of [b], returns the rest.
  Uint8List _parts(Uint8List b) {
    var at = 0;
    while (true) {
      final h = _find(b, _crlf2, at);
      if (h < 0) break;
      final head = latin1.decode(b.sublist(at, h));
      final m = RegExp(r'Content-Length:\s*(\d+)', caseSensitive: false).firstMatch(head);
      if (m == null) {
        at = h + 4;
        continue;
      }
      final n = int.parse(m.group(1)!), start = h + 4;
      if (b.length < start + n) break;
      _frame(Uint8List.sublistView(b, start, start + n));
      at = start + n;
    }
    return at == 0 ? b : Uint8List.sublistView(b, at);
  }

  int _find(Uint8List b, Uint8List pat, int from) {
    for (var i = from; i + pat.length <= b.length; i++) {
      if (b[i] == pat[0] && b[i + 1] == pat[1] && b[i + 2] == pat[2] && b[i + 3] == pat[3]) return i;
    }
    return -1;
  }

  void _frame(Uint8List jpeg) {
    stats.parts++;
    if (_busy) {
      stats.dropped++; // newest wins: a frame that arrives while one is decoding is skipped
      return;
    }
    _busy = true;
    ui.decodeImageFromList(Uint8List.fromList(jpeg), (img) {
      _busy = false;
      stats.decoded++;
      final old = frame.value;
      frame.value = img;
      old?.dispose();
    });
  }

  void stop() {
    _run = false;
    _http?.close(force: true);
    frame.value?.dispose();
    frame.value = null;
  }
}

class FeedView extends StatelessWidget {
  const FeedView({super.key, required this.feed, this.hud = true});
  final MjpegFeed feed;
  final bool hud;
  @override
  Widget build(BuildContext context) {
    return ClipRect(
      child: Stack(fit: StackFit.expand, children: [
        ValueListenableBuilder<ui.Image?>(
          valueListenable: feed.frame,
          builder: (_, img, _) => RepaintBoundary(child: CustomPaint(painter: _FramePainter(img))),
        ),
        if (hud)
          Positioned(
            left: 8,
            bottom: 8,
            child: _Hud(feed),
          ),
      ]),
    );
  }
}

class _FramePainter extends CustomPainter {
  _FramePainter(this.img);
  final ui.Image? img;
  @override
  void paint(Canvas c, Size s) {
    c.drawRect(Offset.zero & s, Paint()..color = const Color(0xFF000000));
    final i = img;
    if (i == null) return;
    final src = Rect.fromLTWH(0, 0, i.width.toDouble(), i.height.toDouble());
    final k = (s.width / src.width) < (s.height / src.height) ? s.width / src.width : s.height / src.height;
    final dst = Rect.fromCenter(center: s.center(Offset.zero), width: src.width * k, height: src.height * k);
    c.drawImageRect(i, src, dst, Paint()..filterQuality = FilterQuality.medium);
  }

  @override
  bool shouldRepaint(_FramePainter o) => o.img != img;
}

/// Frames per second as the app sees them: received parts, decoded frames, MB/s over the last second.
class _Hud extends StatefulWidget {
  const _Hud(this.feed);
  final MjpegFeed feed;
  @override
  State<_Hud> createState() => _HudState();
}

class _HudState extends State<_Hud> {
  Timer? _t;
  String s = '';
  int _p = 0, _d = 0, _b = 0;
  @override
  void initState() {
    super.initState();
    _t = Timer.periodic(const Duration(seconds: 1), (_) {
      final st = widget.feed.stats;
      setState(() => s = 'feed ${st.parts - _p} parts/s  ${st.decoded - _d} decoded/s  ${((st.bytes - _b) / 1048576).toStringAsFixed(1)} MB/s  dropped ${st.dropped}');
      _p = st.parts;
      _d = st.decoded;
      _b = st.bytes;
    });
  }

  @override
  void dispose() {
    _t?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 3),
        color: const Color(0xAA000000),
        child: Text(s, style: ts(11, color: text)),
      );
}
