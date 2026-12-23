String _two(int n) => n.toString().padLeft(2, '0');

/// ISO 时间：2026-12-24T10:00:00Z。
String formatIso(DateTime? dt) {
  if (dt == null) return '—';
  final u = dt.toUtc();
  return '${u.year}-${_two(u.month)}-${_two(u.day)}'
      'T${_two(u.hour)}:${_two(u.minute)}:${_two(u.second)}Z';
}

/// 日期：2026-12-24。
String formatDate(DateTime? dt) {
  if (dt == null) return '—';
  final u = dt.toUtc();
  return '${u.year}-${_two(u.month)}-${_two(u.day)}';
}

/// 等待时长：HH:MM:SS（从 synced_at 到当前时间，负数按 0）。
String formatWaiting(DateTime? syncedAt, {DateTime? now}) {
  if (syncedAt == null) return '—';
  final diff = (now ?? DateTime.now().toUtc()).difference(syncedAt.toUtc());
  final s = diff.isNegative ? 0 : diff.inSeconds;
  final h = s ~/ 3600;
  final m = (s % 3600) ~/ 60;
  final sec = s % 60;
  return '${_two(h)}:${_two(m)}:${_two(sec)}';
}
