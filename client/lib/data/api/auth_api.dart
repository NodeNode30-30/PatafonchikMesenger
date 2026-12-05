import 'dart:io';

import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../models/user_model.dart';
import 'api_client.dart';

final authApiProvider = Provider<AuthApi>((ref) {
  return AuthApi(ref.watch(apiClientProvider));
});

class ServerStatus {
  final bool needsSetup;
  final String version;

  const ServerStatus({required this.needsSetup, required this.version});
}

class AuthResult {
  final AppUser user;
  final AuthTokens tokens;

  const AuthResult({required this.user, required this.tokens});
}

class AuthApi {
  final ApiClient _client;

  AuthApi(this._client);

  Future<bool> checkHealth() async {
    try {
      final res = await _client.dio.get<Map<String, dynamic>>('/health');
      return res.statusCode == 200 && res.data?['status'] == 'ok';
    } catch (_) {
      return false;
    }
  }

  Future<ServerStatus> getStatus() async {
    try {
      final res = await _client.dio.get<Map<String, dynamic>>('/api/v1/auth/status');
      final data = res.data ?? {};
      return ServerStatus(
        needsSetup: (data['needs_setup'] as bool?) ?? false,
        version: (data['version'] as String?) ?? '1.0.0',
      );
    } catch (e) {
      throw ApiClient.mapError(e);
    }
  }

  Future<AuthResult> setup({
    required String setupCode,
    required String username,
    required String password,
    required String displayName,
  }) async {
    try {
      final res = await _client.dio.post<Map<String, dynamic>>(
        '/api/v1/auth/setup',
        data: {
          'setup_code': setupCode.trim(),
          'username': username.trim(),
          'password': password,
          'display_name': displayName.trim(),
          'device_name': _deviceName(),
        },
      );
      return _parseAuthResult(res.data!);
    } catch (e) {
      throw ApiClient.mapError(e);
    }
  }

  Future<void> checkTicket(String code) async {
    try {
      await _client.dio.post<Map<String, dynamic>>(
        '/api/v1/auth/ticket/check',
        data: {'code': code.trim().toUpperCase()},
      );
    } catch (e) {
      throw ApiClient.mapError(e);
    }
  }

  Future<AuthResult> register({
    required String ticketCode,
    required String username,
    required String password,
    required String displayName,
  }) async {
    try {
      final res = await _client.dio.post<Map<String, dynamic>>(
        '/api/v1/auth/register',
        data: {
          'ticket_code': ticketCode.trim().toUpperCase(),
          'username': username.trim(),
          'password': password,
          'display_name': displayName.trim(),
          'device_name': _deviceName(),
        },
      );
      return _parseAuthResult(res.data!);
    } catch (e) {
      throw ApiClient.mapError(e);
    }
  }

  Future<AuthResult> login({
    required String username,
    required String password,
  }) async {
    try {
      final res = await _client.dio.post<Map<String, dynamic>>(
        '/api/v1/auth/login',
        data: {
          'username': username.trim(),
          'password': password,
          'device_name': _deviceName(),
        },
      );
      return _parseAuthResult(res.data!);
    } catch (e) {
      throw ApiClient.mapError(e);
    }
  }

  Future<void> logout() async {
    try {
      await _client.dio.post('/api/v1/auth/logout');
    } catch (_) {
      // Игнорируем сетевые ошибки при выходе — локальные токены всё равно удаляются.
    }
  }

  AuthResult _parseAuthResult(Map<String, dynamic> data) {
    return AuthResult(
      user: AppUser.fromJson(data['user'] as Map<String, dynamic>),
      tokens: AuthTokens.fromJson(data['tokens'] as Map<String, dynamic>),
    );
  }

  String _deviceName() {
    if (Platform.isAndroid) return 'Android';
    if (Platform.isIOS) return 'iOS';
    return Platform.operatingSystem;
  }
}
