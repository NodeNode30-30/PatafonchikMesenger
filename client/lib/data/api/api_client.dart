import 'dart:async';

import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../models/user_model.dart';
import '../storage/secure_store.dart';

final apiClientProvider = Provider<ApiClient>((ref) {
  final store = ref.watch(secureStoreProvider);
  return ApiClient(store);
});

class ApiException implements Exception {
  final String message;
  final int? statusCode;

  const ApiException(this.message, {this.statusCode});

  @override
  String toString() => message;
}

class ApiClient {
  final SecureStore _store;
  late final Dio dio;

  Completer<bool>? _refreshCompleter;
  void Function()? onForceLogout;

  ApiClient(this._store) {
    dio = Dio(
      BaseOptions(
        connectTimeout: const Duration(seconds: 12),
        receiveTimeout: const Duration(seconds: 25),
        sendTimeout: const Duration(seconds: 30),
        headers: const {
          'Accept': 'application/json',
        },
      ),
    );

    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) async {
          options.baseUrl = await _store.getServerUrl();
          final token = await _store.getAccessToken();
          if (token != null && token.isNotEmpty) {
            options.headers['Authorization'] = 'Bearer $token';
          }
          handler.next(options);
        },
        onError: (err, handler) async {
          final status = err.response?.statusCode;
          final path = err.requestOptions.path;
          final isAuthEndpoint = path.contains('/auth/login') ||
              path.contains('/auth/register') ||
              path.contains('/auth/setup') ||
              path.contains('/auth/refresh');

          if (status == 401 &&
              !isAuthEndpoint &&
              err.requestOptions.extra['_retried'] != true) {
            final refreshed = await _tryRefreshToken();
            if (refreshed) {
              final opts = err.requestOptions;
              opts.extra['_retried'] = true;
              final newToken = await _store.getAccessToken();
              if (newToken != null) {
                opts.headers['Authorization'] = 'Bearer $newToken';
              }
              try {
                final response = await dio.fetch(opts);
                return handler.resolve(response);
              } on DioException catch (retryErr) {
                return handler.next(retryErr);
              }
            }
          }
          handler.next(err);
        },
      ),
    );
  }

  Future<bool> _tryRefreshToken() async {
    if (_refreshCompleter != null) {
      return _refreshCompleter!.future;
    }
    _refreshCompleter = Completer<bool>();
    try {
      final refreshToken = await _store.getRefreshToken();
      if (refreshToken == null || refreshToken.isEmpty) {
        await _store.clearAuth();
        onForceLogout?.call();
        _refreshCompleter!.complete(false);
        return false;
      }

      final baseUrl = await _store.getServerUrl();
      final refreshDio = Dio(
        BaseOptions(
          baseUrl: baseUrl,
          connectTimeout: const Duration(seconds: 10),
          receiveTimeout: const Duration(seconds: 15),
        ),
      );

      final res = await refreshDio.post<Map<String, dynamic>>(
        '/api/v1/auth/refresh',
        data: {'refresh_token': refreshToken},
      );

      final data = res.data;
      if (data == null || data['tokens'] == null) {
        await _store.clearAuth();
        onForceLogout?.call();
        _refreshCompleter!.complete(false);
        return false;
      }

      final tokens = AuthTokens.fromJson(data['tokens'] as Map<String, dynamic>);
      await _store.saveTokens(tokens);
      if (data['user'] != null) {
        final user = AppUser.fromJson(data['user'] as Map<String, dynamic>);
        await _store.saveUser(user);
      }

      _refreshCompleter!.complete(true);
      return true;
    } on DioException catch (e) {
      if (e.response?.statusCode == 401 || e.response?.statusCode == 403) {
        await _store.clearAuth();
        onForceLogout?.call();
      }
      _refreshCompleter!.complete(false);
      return false;
    } catch (_) {
      _refreshCompleter!.complete(false);
      return false;
    } finally {
      _refreshCompleter = null;
    }
  }

  static ApiException mapError(Object error) {
    if (error is ApiException) return error;
    if (error is DioException) {
      final data = error.response?.data;
      final status = error.response?.statusCode;
      if (data is Map && data['error'] is String) {
        return ApiException(data['error'] as String, statusCode: status);
      }
      switch (error.type) {
        case DioExceptionType.connectionTimeout:
        case DioExceptionType.sendTimeout:
        case DioExceptionType.receiveTimeout:
          return const ApiException('Сервер не отвечает. Проверьте подключение.');
        case DioExceptionType.connectionError:
          return const ApiException('Не удалось подключиться к серверу.');
        default:
          return ApiException(
            'Ошибка сети. Попробуйте позже.',
            statusCode: status,
          );
      }
    }
    return const ApiException('Произошла непредвиденная ошибка.');
  }
}
