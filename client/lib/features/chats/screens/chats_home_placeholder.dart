import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/theme/app_theme.dart';
import '../../../widgets/cosmic_widgets.dart';
import '../../auth/auth_provider.dart';

/// Временный стартовый экран авторизованного пользователя (будет заменён на список чатов на Этапе 3).
class ChatsHomeScreen extends ConsumerWidget {
  const ChatsHomeScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final user = ref.watch(authProvider).user;

    return Scaffold(
      backgroundColor: Colors.transparent,
      appBar: AppBar(
        title: const Text('Patafonchik'),
        actions: [
          IconButton(
            tooltip: 'Выйти',
            icon: const Icon(Icons.logout),
            onPressed: () => ref.read(authProvider.notifier).logout(),
          ),
        ],
      ),
      body: Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: CosmicCard(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                const Icon(Icons.auto_awesome,
                    color: AppColors.accentEnd, size: 44),
                const SizedBox(height: 12),
                Text(
                  'Добро пожаловать, ${user?.displayName ?? ''}!',
                  style: Theme.of(context).textTheme.titleLarge,
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 6),
                Text(
                  '@${user?.username ?? ''} • ${user?.isAdmin == true ? 'Администратор' : 'Участник'}',
                  style: const TextStyle(color: AppColors.textSecondary),
                ),
                const SizedBox(height: 16),
                const Text(
                  'Авторизация и космическая тема готовы. На Этапе 3 здесь появится список чатов, Public Patafonchik и окно переписки.',
                  textAlign: TextAlign.center,
                  style: TextStyle(color: AppColors.textSecondary, fontSize: 13),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
