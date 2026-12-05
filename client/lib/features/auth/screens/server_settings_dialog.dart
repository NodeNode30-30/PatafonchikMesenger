import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/constants.dart';
import '../../../core/theme/app_theme.dart';
import '../../../data/api/auth_api.dart';
import '../../../data/storage/secure_store.dart';
import '../auth_provider.dart';

Future<void> showServerSettingsDialog(BuildContext context) {
  return showDialog<void>(
    context: context,
    builder: (ctx) => const _ServerSettingsDialog(),
  );
}

class _ServerSettingsDialog extends ConsumerStatefulWidget {
  const _ServerSettingsDialog();

  @override
  ConsumerState<_ServerSettingsDialog> createState() =>
      _ServerSettingsDialogState();
}

class _ServerSettingsDialogState extends ConsumerState<_ServerSettingsDialog> {
  final _controller = TextEditingController();
  bool _checking = false;
  String? _statusText;
  bool _statusOk = false;

  @override
  void initState() {
    super.initState();
    _loadCurrent();
  }

  Future<void> _loadCurrent() async {
    final url = await ref.read(secureStoreProvider).getServerUrl();
    if (mounted) {
      _controller.text = url;
    }
  }

  Future<void> _testAndSave() async {
    final raw = _controller.text.trim();
    if (!raw.startsWith('http://') && !raw.startsWith('https://')) {
      setState(() {
        _statusOk = false;
        _statusText = 'Адрес должен начинаться с https:// или http://';
      });
      return;
    }

    setState(() {
      _checking = true;
      _statusText = null;
    });

    final store = ref.read(secureStoreProvider);
    await store.setCustomServerUrl(raw);
    final ok = await ref.read(authApiProvider).checkHealth();

    if (!mounted) return;
    setState(() {
      _checking = false;
      _statusOk = ok;
      _statusText = ok
          ? 'Сервер на связи! Адрес сохранён.'
          : 'Адрес сохранён, но сервер не отвечает.';
    });

    if (ok) {
      await ref.read(authProvider.notifier).initialize();
    }
  }

  Future<void> _resetDefault() async {
    await ref.read(secureStoreProvider).setCustomServerUrl(null);
    _controller.text = AppConstants.defaultServerUrl;
    setState(() {
      _statusOk = true;
      _statusText = 'Сброшено на адрес по умолчанию.';
    });
    await ref.read(authProvider.notifier).initialize();
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Настройки сервера'),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            'Укажите адрес вашего сервера Patafonchik (например, домен Cloudflare Tunnel).',
            style: TextStyle(color: AppColors.textSecondary, fontSize: 13),
          ),
          const SizedBox(height: 14),
          TextField(
            controller: _controller,
            keyboardType: TextInputType.url,
            autocorrect: false,
            decoration: const InputDecoration(
              labelText: 'Адрес сервера',
              hintText: 'https://chat.example.com',
            ),
          ),
          if (_statusText != null) ...[
            const SizedBox(height: 12),
            Text(
              _statusText!,
              style: TextStyle(
                color: _statusOk ? AppColors.online : AppColors.warning,
                fontSize: 13,
              ),
            ),
          ],
        ],
      ),
      actions: [
        TextButton(
          onPressed: _checking ? null : _resetDefault,
          child: const Text('Сбросить'),
        ),
        TextButton(
          onPressed: _checking ? null : () => Navigator.of(context).pop(),
          child: const Text('Закрыть'),
        ),
        FilledButton(
          onPressed: _checking ? null : _testAndSave,
          child: _checking
              ? const SizedBox(
                  width: 18,
                  height: 18,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : const Text('Проверить и сохранить'),
        ),
      ],
    );
  }
}
