import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../data/api/api_client.dart';
import '../../data/api/auth_api.dart';
import '../../data/models/user_model.dart';
import '../../data/storage/secure_store.dart';

enum AuthPhase {
  loading,
  needsSetup,
  unauthenticated,
  authenticated,
}

class AuthState {
  final AuthPhase phase;
  final AppUser? user;
  final String? serverError;
  final String? pendingAvatarPath;

  const AuthState({
    required this.phase,
    this.user,
    this.serverError,
    this.pendingAvatarPath,
  });

  AuthState copyWith({
    AuthPhase? phase,
    AppUser? user,
    String? serverError,
    String? pendingAvatarPath,
  }) {
    return AuthState(
      phase: phase ?? this.phase,
      user: user ?? this.user,
      serverError: serverError,
      pendingAvatarPath: pendingAvatarPath ?? this.pendingAvatarPath,
    );
  }
}

final authProvider = NotifierProvider<AuthNotifier, AuthState>(
  AuthNotifier.new,
);

class AuthNotifier extends Notifier<AuthState> {
  @override
  AuthState build() {
    final apiClient = ref.watch(apiClientProvider);
    apiClient.onForceLogout = _handleForceLogout;
    Future.microtask(initialize);
    return const AuthState(phase: AuthPhase.loading);
  }

  Future<void> initialize() async {
    state = const AuthState(phase: AuthPhase.loading);
    final store = ref.read(secureStoreProvider);
    final authApi = ref.read(authApiProvider);

    final token = await store.getAccessToken();
    final savedUser = await store.getSavedUser();
    if (token != null && token.isNotEmpty && savedUser != null) {
      state = AuthState(phase: AuthPhase.authenticated, user: savedUser);
      return;
    }

    try {
      final status = await authApi.getStatus();
      if (status.needsSetup) {
        state = const AuthState(phase: AuthPhase.needsSetup);
      } else {
        state = const AuthState(phase: AuthPhase.unauthenticated);
      }
    } catch (e) {
      state = AuthState(
        phase: AuthPhase.unauthenticated,
        serverError: e.toString(),
      );
    }
  }

  Future<void> completeSetup({
    required String setupCode,
    required String username,
    required String password,
    required String displayName,
  }) async {
    final authApi = ref.read(authApiProvider);
    final store = ref.read(secureStoreProvider);
    final res = await authApi.setup(
      setupCode: setupCode,
      username: username,
      password: password,
      displayName: displayName,
    );
    await store.saveTokens(res.tokens);
    await store.saveUser(res.user);
    state = AuthState(phase: AuthPhase.authenticated, user: res.user);
  }

  Future<void> login({
    required String username,
    required String password,
  }) async {
    final authApi = ref.read(authApiProvider);
    final store = ref.read(secureStoreProvider);
    final res = await authApi.login(username: username, password: password);
    await store.saveTokens(res.tokens);
    await store.saveUser(res.user);
    state = AuthState(phase: AuthPhase.authenticated, user: res.user);
  }

  Future<void> registerByTicket({
    required String ticketCode,
    required String username,
    required String password,
    required String displayName,
    String? avatarFilePath,
  }) async {
    final authApi = ref.read(authApiProvider);
    final store = ref.read(secureStoreProvider);
    final res = await authApi.register(
      ticketCode: ticketCode,
      username: username,
      password: password,
      displayName: displayName,
    );
    await store.saveTokens(res.tokens);
    await store.saveUser(res.user);
    state = AuthState(
      phase: AuthPhase.authenticated,
      user: res.user,
      pendingAvatarPath: avatarFilePath,
    );
  }

  void updateUser(AppUser user) {
    ref.read(secureStoreProvider).saveUser(user);
    state = state.copyWith(user: user);
  }

  Future<void> logout() async {
    final authApi = ref.read(authApiProvider);
    final store = ref.read(secureStoreProvider);
    await authApi.logout();
    await store.clearAuth();
    state = const AuthState(phase: AuthPhase.unauthenticated);
  }

  void _handleForceLogout() {
    state = const AuthState(phase: AuthPhase.unauthenticated);
  }
}
