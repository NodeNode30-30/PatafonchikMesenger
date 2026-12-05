import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../features/auth/auth_provider.dart';
import '../../features/auth/screens/login_screen.dart';
import '../../features/auth/screens/setup_screen.dart';
import '../../features/auth/screens/ticket_register_screen.dart';
import '../../features/chats/screens/chats_home_placeholder.dart';

final routerProvider = Provider<GoRouter>((ref) {
  final notifier = _RouterRefreshNotifier(ref);

  return GoRouter(
    initialLocation: '/splash',
    refreshListenable: notifier,
    redirect: (context, state) {
      final authState = ref.read(authProvider);
      final loc = state.matchedLocation;

      if (authState.phase == AuthPhase.loading) {
        return loc == '/splash' ? null : '/splash';
      }

      if (authState.phase == AuthPhase.needsSetup) {
        return loc == '/setup' ? null : '/setup';
      }

      if (authState.phase == AuthPhase.unauthenticated) {
        if (loc == '/login' || loc == '/ticket') return null;
        return '/login';
      }

      if (authState.phase == AuthPhase.authenticated) {
        if (loc == '/splash' ||
            loc == '/login' ||
            loc == '/setup' ||
            loc == '/ticket') {
          return '/chats';
        }
      }
      return null;
    },
    routes: [
      GoRoute(
        path: '/splash',
        builder: (_, __) => const _SplashScreen(),
      ),
      GoRoute(
        path: '/setup',
        builder: (_, __) => const SetupScreen(),
      ),
      GoRoute(
        path: '/login',
        builder: (_, __) => const LoginScreen(),
      ),
      GoRoute(
        path: '/ticket',
        builder: (_, __) => const TicketRegisterScreen(),
      ),
      GoRoute(
        path: '/chats',
        builder: (_, __) => const ChatsHomeScreen(),
      ),
    ],
  );
});

class _RouterRefreshNotifier extends ChangeNotifier {
  _RouterRefreshNotifier(Ref ref) {
    ref.listen<AuthState>(authProvider, (_, __) => notifyListeners());
  }
}

class _SplashScreen extends StatelessWidget {
  const _SplashScreen();

  @override
  Widget build(BuildContext context) {
    return const Scaffold(
      backgroundColor: Colors.transparent,
      body: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            CircularProgressIndicator(),
            SizedBox(height: 16),
            Text('Подключаемся к орбите...'),
          ],
        ),
      ),
    );
  }
}
