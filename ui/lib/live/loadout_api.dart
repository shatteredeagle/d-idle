// The four calls the Hero section's loadout editor makes (V internal/watch/loadoutapi.go, loadoutpanels.go):
// PUT /api/loadout and POST /api/loadout/undo on the answer listener, GET and POST /api/loadout/preview on the viewer.
// Every reply is an ActionReply: a refusal is a reply with ok false (404/503 "off" on an older bot), only a network failure throws.
import 'action_api.dart';

abstract class LoadoutApi {
  /// PUT {rev, loadout: file}: stores [file] (a didle.loadout/1 object) when [rev] is still the stored revision.
  Future<ActionReply> put(String rev, Map<String, dynamic> file);

  /// POST {rev}: back to the previous stored file, one step.
  Future<ActionReply> undo(String rev);

  /// GET /api/loadout/preview: the sample situations (presets, tweaks) the preview is asked in.
  Future<ActionReply> situations();

  /// POST /api/loadout/preview {loadout, preset, tweaks}: what [file] would pick beside the saved list. Changes nothing.
  Future<ActionReply> preview(
    Map<String, dynamic> file,
    String preset,
    Map<String, String> tweaks,
  );
}
