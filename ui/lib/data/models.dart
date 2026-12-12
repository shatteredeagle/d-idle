// Typed views of the watch API replies the first slice uses (docs/watch-api.md). Unknown keys are ignored (additive contract).

class ApiConfig {
  ApiConfig(Map<String, dynamic> j)
    : contract = j['contract'] as String? ?? '',
      contractMin = j['contractMin'] as String? ?? '';
  final String contract, contractMin;
}

class HeroStatus {
  HeroStatus(Map<String, dynamic> j)
    : known = j['known'] as bool? ?? false,
      name = j['name'] as String? ?? '',
      cls = j['class'] as String? ?? '',
      level = (j['level'] as num?)?.toInt() ?? 0,
      area = j['area'] as String? ?? '',
      life = (j['life'] as num?)?.toInt() ?? 0,
      maxLife = (j['maxLife'] as num?)?.toInt() ?? 0,
      mana = (j['mana'] as num?)?.toInt() ?? 0,
      maxMana = (j['maxMana'] as num?)?.toInt() ?? 0,
      xp = (j['xp'] as num?)?.toInt() ?? 0,
      xpLevel = (j['xpLevel'] as num?)?.toInt() ?? 0,
      xpNext = (j['xpNext'] as num?)?.toInt() ?? 0,
      gold = (j['gold'] as num?)?.toInt() ?? 0,
      stashGold = (j['stashGold'] as num?)?.toInt() ?? 0,
      activity = j['activity'] as String? ?? '',
      goal = ((j['goal'] as Map?)?['text']) as String? ?? '',
      kills = (((j['goal'] as Map?)?['kills']) as num?)?.toInt() ?? 0;
  final bool known;
  final String name, cls, area, activity, goal;
  final int level,
      life,
      maxLife,
      mana,
      maxMana,
      xp,
      xpLevel,
      xpNext,
      gold,
      stashGold,
      kills;

  double get lifeFrac => maxLife > 0 ? (life / maxLife).clamp(0.0, 1.0) : 0;
  double get manaFrac => maxMana > 0 ? (mana / maxMana).clamp(0.0, 1.0) : 0;
  double get xpFrac => xpNext > xpLevel
      ? ((xp - xpLevel) / (xpNext - xpLevel)).clamp(0.0, 1.0)
      : 0;
}

class Glance {
  Glance(Map<String, dynamic> j)
    : seq = (j['seq'] as num?)?.toInt() ?? 0,
      tone = ((j['sentence'] as Map?)?['tone']) as String? ?? '',
      word = ((j['sentence'] as Map?)?['word']) as String? ?? '',
      reason = ((j['sentence'] as Map?)?['reason']) as String? ?? '',
      needs = [
        for (final n in (j['needs'] as List? ?? const []))
          Need(n as Map<String, dynamic>),
      ];
  final int seq;
  final String tone, word, reason;
  final List<Need> needs;
}

class Need {
  Need(Map<String, dynamic> j)
    : text = j['text'] as String? ?? '',
      sev = j['sev'] as String? ?? '';
  final String text, sev;
}

class Uptime {
  Uptime(Map<String, dynamic> j)
    : deaths = (j['deaths'] as num?)?.toInt() ?? 0,
      text = j['text'] as String? ?? '';
  final int deaths;
  final String text;
}
