import 'dart:convert';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../../core/constants.dart';
import '../models/user_model.dart';

final secureStoreProvider = Provider<SecureStore>((ref) => SecureStore());

class SecureStore {
  static const _kAccessToken = 'pata_access_token';
  static const _kRefreshToken = 'pata_refresh_token';
  static const _kUserJson = 'pata_user_json';
  static const _kCustomServerUrl = 'pata_custom_server_url';
  static const _kBgServiceEnabled = 'pata_bg_service_enabled';

  final FlutterSecureStorage _storage = const FlutterSecureStorage(
    aOptions: AndroidOptions(encryptedSharedPreferences: true),
  );

  Future<void> saveTokens(AuthTokens tokens) async {
    await _storage.write(key: _kAccessToken, value: tokens.accessToken);
    await _storage.write(key: _kRefreshToken, value: tokens.refreshToken);
  }

  Future<String?> getAccessToken() => _storage.read(key: _kAccessToken);

  Future<String?> getRefreshToken() => _storage.read(key: _kRefreshToken);

  Future<void> clearAuth() async {
    await _storage.delete(key: _kAccessToken);
    await _storage.delete(key: _kRefreshToken);
    await _storage.delete(key: _kUserJson);
  }

  Future<void> saveUser(AppUser user) async {
    await _storage.write(key: _kUserJson, value: jsonEncode(user.toJson()));
  }

  Future<AppUser?> getSavedUser() async {
    final raw = await _storage.read(key: _kUserJson);
    if (raw == null || raw.isEmpty) return null;
    try {
      return AppUser.fromJson(jsonDecode(raw) as Map<String, dynamic>);
    } catch (_) {
      return null;
    }
  }

  Future<String> getServerUrl() async {
    final custom = await _storage.read(key: _kCustomServerUrl);
    if (custom != null && custom.trim().isNotEmpty) {
      return AppConstants.normalizeServerUrl(custom);
    }
    return AppConstants.normalizeServerUrl(AppConstants.defaultServerUrl);
  }

  Future<String?> getCustomServerUrl() =>
      _storage.read(key: _kCustomServerUrl);

  Future<void> setCustomServerUrl(String? url) async {
    if (url == null || url.trim().isEmpty) {
      await _storage.delete(key: _kCustomServerUrl);
      return;
    }
    await _storage.write(
      key: _kCustomServerUrl,
      value: AppConstants.normalizeServerUrl(url),
    );
  }

  Future<bool> isBackgroundServiceEnabled() async {
    final val = await _storage.read(key: _kBgServiceEnabled);
    if (val == null) return true;
    return val == '1';
  }

  Future<void> setBackgroundServiceEnabled(bool enabled) async {
    await _storage.write(
      key: _kBgServiceEnabled,
      value: enabled ? '1' : '0',
    );
  }
}
