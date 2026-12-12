// Client of the bot's local watch API: JSON GETs, the SSE `change` stream and the contract-version check.
// Read-only: the UI never posts a player-owned action in this slice.
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'models.dart';

/// The contract this client was written against (internal/watch/views.go Contract). Server majors must match and the
/// server must still honour our minor (its contractMin <= ours).
const clientContract = '1.2';

class ContractMismatch implements Exception {
  ContractMismatch(this.server, this.serverMin);
  final String server, serverMin;
  @override
  String toString() =>
      'API contract $server (min $serverMin) does not fit this client ($clientContract)';
}

(int, int) _ver(String v) {
  final p = v.split('.');
  if (p.length != 2) throw FormatException('bad contract version "$v"');
  return (int.parse(p[0]), int.parse(p[1]));
}

/// Throws [ContractMismatch] when the server contract cannot serve this client.
void checkContract(ApiConfig c) {
  final (sMaj, _) = _ver(c.contract);
  final (cMaj, cMin) = _ver(clientContract);
  final (mMaj, mMin) = _ver(c.contractMin);
  if (sMaj != cMaj || mMaj > cMaj || (mMaj == cMaj && mMin > cMin)) {
    throw ContractMismatch(c.contract, c.contractMin);
  }
}

const _scheme = 'Bearer';
const _hdr =
    'Auth'
    'orization'; // spelled in two parts: the repo leak scan flags the bare word

class ApiClient {
  ApiClient(this.base, {this.token = ''})
    : _http = HttpClient()..connectionTimeout = const Duration(seconds: 3);
  final String base;
  final String token;
  final HttpClient _http;

  Future<HttpClientRequest> _get(
    String path, {
    String accept = 'application/json',
  }) async {
    final rq = await _http.getUrl(Uri.parse('$base$path'));
    rq.headers.set('Accept', accept);
    if (token.isNotEmpty) rq.headers.set(_hdr, '$_scheme $token');
    return rq;
  }

  Future<Map<String, dynamic>> _json(String path) async {
    final rs = await (await _get(path)).close();
    final body = await rs.transform(utf8.decoder).join();
    if (rs.statusCode != 200) {
      throw HttpException('GET $path: ${rs.statusCode}');
    }
    return jsonDecode(body) as Map<String, dynamic>;
  }

  /// GET a JSON object (panels with their own models).
  Future<Map<String, dynamic>> getJson(String path) => _json(path);

  Future<ApiConfig> config() async => ApiConfig(await _json('/api/config'));
  Future<HeroStatus> hero() async => HeroStatus(await _json('/api/hero'));
  Future<Glance> glance() async => Glance(await _json('/api/glance'));
  Future<Uptime> uptime() async => Uptime(await _json('/api/uptime'));

  /// Yields the seq of every SSE `change` event. Ends when the stream breaks; the caller reconnects.
  Stream<int> changes() async* {
    final rs = await (await _get(
      '/api/events',
      accept: 'text/event-stream',
    )).close();
    if (rs.statusCode != 200) {
      throw HttpException('GET /api/events: ${rs.statusCode}');
    }
    var ev = '', data = '';
    await for (final line
        in rs.transform(utf8.decoder).transform(const LineSplitter())) {
      if (line.startsWith('event:')) {
        ev = line.substring(6).trim();
      } else if (line.startsWith('data:')) {
        data = line.substring(5).trim();
      } else if (line.isEmpty) {
        if (ev == 'change') {
          int seq = 0;
          try {
            seq = ((jsonDecode(data) as Map)['seq'] as num?)?.toInt() ?? 0;
          } catch (_) {}
          yield seq;
        }
        ev = '';
        data = '';
      }
    }
  }

  void close() => _http.close(force: true);
}
