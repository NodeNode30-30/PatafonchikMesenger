import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/theme/app_theme.dart';
import '../../../widgets/cosmic_widgets.dart';
import '../auth_provider.dart';
import 'server_settings_dialog.dart';

class SetupScreen extends ConsumerStatefulWidget {
  const SetupScreen({super.key});

  @override
  ConsumerState<SetupScreen> createState() => _SetupScreenState();
}

class _SetupScreenState extends ConsumerState<SetupScreen> {
  final _formKey = GlobalKey<FormState>();
  final _setupCodeCtrl = TextEditingController();
  final _usernameCtrl = TextEditingController();
  final _displayNameCtrl = TextEditingController();
  final _passwordCtrl = TextEditingController();

  bool _obscurePassword = true;
  bool _loading = false;
  String? _error;

  @override
  void dispose() {
    _setupCodeCtrl.dispose();
    _usernameCtrl.dispose();
    _displayNameCtrl.dispose();
    _passwordCtrl.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!_formKey.currentState!.validate()) return;
    setState(() {
      _loading = true;
      _error = null;
    });

    try {
      await ref.read(authProvider.notifier).completeSetup(
            setupCode: _setupCodeCtrl.text,
            username: _usernameCtrl.text,
            password: _passwordCtrl.text,
            displayName: _displayNameCtrl.text,
          );
    } catch (e) {
      if (mounted) {
        setState(() => _error = e.toString());
      }
    } finally {
      if (mounted) {
        setState(() => _loading = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: Colors.transparent,
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 24),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 440),
              child: Column(
                children: [
                  PatafonchikLogo(
                    onLongPress: () => showServerSettingsDialog(context),
                  ),
                  const SizedBox(height: 24),
                  CosmicCard(
                    child: Form(
                      key: _formKey,
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          const Text(
                            'Первичная настройка',
                            style: TextStyle(
                              color: AppColors.textPrimary,
                              fontSize: 20,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                          const SizedBox(height: 6),
                          const Text(
                            'Создайте аккаунт администратора. После завершения эта форма закроется навсегда.',
                            style: TextStyle(
                              color: AppColors.textSecondary,
                              fontSize: 13,
                            ),
                          ),
                          const SizedBox(height: 18),
                          TextFormField(
                            controller: _setupCodeCtrl,
                            obscureText: true,
                            decoration: const InputDecoration(
                              labelText: 'Код установки (SETUP_CODE)',
                              prefixIcon: Icon(Icons.key_outlined),
                            ),
                            validator: (v) => (v == null || v.trim().isEmpty)
                                ? 'Введите код установки с сервера'
                                : null,
                          ),
                          const SizedBox(height: 14),
                          TextFormField(
                            controller: _usernameCtrl,
                            autocorrect: false,
                            decoration: const InputDecoration(
                              labelText: 'Логин администратора',
                              hintText: 'admin',
                              prefixIcon: Icon(Icons.alternate_email),
                            ),
                            validator: (v) {
                              final clean = (v ?? '').trim();
                              if (!RegExp(r'^[a-zA-Z0-9_]{3,24}$')
                                  .hasMatch(clean)) {
                                return '3–24 символа: латиница, цифры или _';
                              }
                              return null;
                            },
                          ),
                          const SizedBox(height: 14),
                          TextFormField(
                            controller: _displayNameCtrl,
                            decoration: const InputDecoration(
                              labelText: 'Ник (отображаемое имя)',
                              prefixIcon: Icon(Icons.badge_outlined),
                            ),
                            validator: (v) {
                              final len = (v ?? '').trim().length;
                              if (len < 2 || len > 32) {
                                return 'От 2 до 32 символов';
                              }
                              return null;
                            },
                          ),
                          const SizedBox(height: 14),
                          TextFormField(
                            controller: _passwordCtrl,
                            obscureText: _obscurePassword,
                            decoration: InputDecoration(
                              labelText: 'Пароль',
                              prefixIcon: const Icon(Icons.lock_outline),
                              suffixIcon: IconButton(
                                icon: Icon(_obscurePassword
                                    ? Icons.visibility_outlined
                                    : Icons.visibility_off_outlined),
                                onPressed: () => setState(
                                  () => _obscurePassword = !_obscurePassword,
                                ),
                              ),
                            ),
                            validator: (v) {
                              if ((v ?? '').length < 8) {
                                return 'Минимум 8 символов';
                              }
                              return null;
                            },
                          ),
                          if (_error != null) ...[
                            const SizedBox(height: 14),
                            Text(
                              _error!,
                              style: const TextStyle(
                                color: AppColors.danger,
                                fontSize: 13,
                              ),
                            ),
                          ],
                          const SizedBox(height: 20),
                          GradientButton(
                            text: 'Создать администратора',
                            icon: Icons.rocket_launch_outlined,
                            isLoading: _loading,
                            onPressed: _submit,
                          ),
                        ],
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
