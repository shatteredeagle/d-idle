// loadoutedit: PUT and undo go to the answer listener, the preview (read-only) to the viewer, with the bodies the Go handlers decode.
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/live/live_api.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('routes, methods and bodies', () async {
    final seen = <String>[];
    Future<HttpServer> serve(String tag) async {
      final s = await HttpServer.bind('127.0.0.1', 0);
      s.listen((rq) async {
        final b = await utf8.decoder.bind(rq).join();
        seen.add('$tag ${rq.method} ${rq.uri.path} $b');
        rq.response.headers.contentType = ContentType.json;
        rq.response.write('{"ok":true}');
        await rq.response.close();
      });
      return s;
    }

    final answer = await serve('answer');
    final view = await serve('view');
    addTearDown(() async {
      await view.close(force: true);
      await answer.close(force: true);
    });
    final api = HttpLiveApi(
      ApiClient('http://127.0.0.1:${view.port}', token: 't'),
      answerAddr: 'http://127.0.0.1:${answer.port}',
    );
    await api.put('r1', {'schema': 'didle.loadout/1', 'follow': 'auto'});
    await api.undo('r2');
    await api.situations();
    await api.preview({'follow': 'auto'}, 'p', {'k': 'v'});
    expect(seen, [
      'answer PUT /api/loadout {"rev":"r1","loadout":{"schema":"didle.loadout/1","follow":"auto"}}',
      'answer POST /api/loadout/undo {"rev":"r2"}',
      'view GET /api/loadout/preview ',
      'view POST /api/loadout/preview {"loadout":{"follow":"auto"},"preset":"p","tweaks":{"k":"v"}}',
    ]);
  });
}
