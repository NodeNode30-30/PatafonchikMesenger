class AppConstants {
  AppConstants._();

  static const String appName = 'Patafonchik';
  static const String publicChannelId = 'channel_public_patafonchik';
  static const String publicChannelName = 'Public Patafonchik';

  // Адрес сервера по умолчанию задаётся при сборке:
  // flutter build apk --dart-define=SERVER_URL=https://your-domain.com
  static const String defaultServerUrl = String.fromEnvironment(
    'SERVER_URL',
    defaultValue: 'http://127.0.0.1:8080',
  );

  static String normalizeServerUrl(String raw) {
    var trimmed = raw.trim();
    while (trimmed.endsWith('/')) {
      trimmed = trimmed.substring(0, trimmed.length - 1);
    }
    return trimmed;
  }

  static String toWebSocketUrl(String httpUrl) {
    final normalized = normalizeServerUrl(httpUrl);
    if (normalized.startsWith('https://')) {
      return 'wss://${normalized.substring(8)}/ws';
    }
    if (normalized.startsWith('http://')) {
      return 'ws://${normalized.substring(7)}/ws';
    }
    return 'wss://$normalized/ws';
  }
}
