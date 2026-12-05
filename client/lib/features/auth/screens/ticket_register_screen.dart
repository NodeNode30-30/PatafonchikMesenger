import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:image_picker/image_picker.dart';

import '../../../core/theme/app_theme.dart';
import '../../../data/api/auth_api.dart';
import '../../../widgets/cosmic_widgets.dart';
import '../auth_provider.dart';

class TicketRegisterScreen extends ConsumerStatefulWidget {
  const TicketRegisterScreen({super.key});

  @override
  ConsumerState<TicketRegisterScreen> createState() =>
      _TicketRegisterScreenState();
}

class _TicketRegisterScreenState extends ConsumerState<TicketRegisterScreen> {
  final _ticketCtrl = TextEditingController();
  final _formKey = GlobalKey<FormState>();
  final _usernameCtrl = TextEditingController();
  final _displayNameCtrl = TextEditingController();
  final _passwordCtrl = TextEditingController();

  bool _ticketVerified = false;
  bool _checkingTicket = false;
  bool _registering = false;
  bool _obscurePassword = true;
  String? _error;
  String? _avatarPath;

  @override
  void dispose() {
    _ticketCtrl.dispose();
    _usernameCtrl.dispose();
    _displayNameCtrl.dispose();
    _passwordCtrl.dispose();
    super.dispose();
  }

  Future<void> _verifyTicket() async {
    final code = _ticketCtrl.text.trim().toUpperCase();
    if (!RegExp(r'^PATA-[A-HJ-KM-NP-Z2-9]{4}-[A-HJ-KM-NP-Z2-9]{4}$')
        .hasMatch(code)) {
      setState(() => _error = 'Введите талон в формате PATA-XXXX-XXXX');
      return;
    }

    setState(() {
      _checkingTicket = true;
      _error = null;
    });

    try {
      await ref.read(authApiProvider).checkTicket(code);
      if (mounted) {
        setState(() => _ticketVerified = true);
      }
    } catch (e) {
      if (mounted) {
        setState(() => _error = e.toString());
      }
    } finally {
      if (mounted) {
        setState(() => _checkingTicket = false);
      }
    }
  }

  Future<void> _pickAvatar() async {
    final picker = ImagePicker();
    final picked = await picker.pickImage(
      source: ImageSource.gallery,
      maxWidth: 1024,
      imageQuality: 88,
    );
    if (picked != null && mounted) {
      setState(() => _avatarPath = picked.path);
    }
  }

  Future<void> _submitRegister() async {
    if (!_formKey.currentState!.validate()) return;
    setState(() {
      _registering = true;
      _error = null;
    });

    try {
      await ref.read(authProvider.notifier).registerByTicket(
            ticketCode: _ticketCtrl.text.trim().toUpperCase(),
            username: _usernameCtrl.text.trim(),
            password: _passwordCtrl.text,
            displayName: _displayNameCtrl.text.trim(),
            avatarFilePath: _avatarPath,
          );
    } catch (e) {
      if (mounted) {
        setState(() => _error = e.toString());
      }
    } finally {
      if (mounted) {
        setState(() => _registering = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: Colors.transparent,
      appBar: AppBar(
        title: const Text('Регистрация по талону'),
      ),
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 16),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 440),
              child: CosmicCard(
                child: !_ticketVerified
                    ? Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          const Icon(
                            Icons.confirmation_number_outlined,
                            color: AppColors.accentEnd,
                            size: 42,
                          ),
                          const SizedBox(height: 14),
                          const Text(
                            'Введите пригласительный талон',
                            textAlign: TextAlign.center,
                            style: TextStyle(
                              color: AppColors.textPrimary,
                              fontSize: 19,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                          const SizedBox(height: 8),
                          const Text(
                            'Регистрация в Patafonchik доступна только по талону от администратора.',
                            textAlign: TextAlign.center,
                            style: TextStyle(
                              color: AppColors.textSecondary,
                              fontSize: 13,
                            ),
                          ),
                          const SizedBox(height: 20),
                          TextField(
                            controller: _ticketCtrl,
                            textCapitalization: TextCapitalization.characters,
                            inputFormatters: [_TicketTextFormatter()],
                            decoration: const InputDecoration(
                              labelText: 'Код талона',
                              hintText: 'PATA-XXXX-XXXX',
                              prefixIcon: Icon(Icons.qr_code_2),
                            ),
                          ),
                          if (_error != null) ...[
                            const SizedBox(height: 12),
                            Text(
                              _error!,
                              style: const TextStyle(
                                  color: AppColors.danger, fontSize: 13),
                            ),
                          ],
                          const SizedBox(height: 20),
                          GradientButton(
                            text: 'Проверить талон',
                            isLoading: _checkingTicket,
                            onPressed: _verifyTicket,
                          ),
                        ],
                      )
                    : Form(
                        key: _formKey,
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            Row(
                              children: [
                                const Icon(Icons.check_circle,
                                    color: AppColors.online, size: 20),
                                const SizedBox(width: 8),
                                Expanded(
                                  child: Text(
                                    'Талон ${_ticketCtrl.text.trim().toUpperCase()} подтверждён',
                                    style: const TextStyle(
                                      color: AppColors.online,
                                      fontWeight: FontWeight.w600,
                                    ),
                                  ),
                                ),
                              ],
                            ),
                            const SizedBox(height: 18),
                            Center(
                              child: GestureDetector(
                                onTap: _pickAvatar,
                                child: Stack(
                                  children: [
                                    Container(
                                      width: 88,
                                      height: 88,
                                      decoration: BoxDecoration(
                                        shape: BoxShape.circle,
                                        gradient: AppColors.accentGradient,
                                        image: _avatarPath != null
                                            ? DecorationImage(
                                                image: FileImage(
                                                    File(_avatarPath!)),
                                                fit: BoxFit.cover,
                                              )
                                            : null,
                                      ),
                                      child: _avatarPath == null
                                          ? const Icon(
                                              Icons.add_a_photo_outlined,
                                              color: Colors.white,
                                              size: 30,
                                            )
                                          : null,
                                    ),
                                    if (_avatarPath != null)
                                      Positioned(
                                        right: 0,
                                        bottom: 0,
                                        child: CircleAvatar(
                                          radius: 14,
                                          backgroundColor:
                                              AppColors.surfaceSolid,
                                          child: IconButton(
                                            padding: EdgeInsets.zero,
                                            iconSize: 16,
                                            icon: const Icon(Icons.close),
                                            onPressed: () => setState(
                                                () => _avatarPath = null),
                                          ),
                                        ),
                                      ),
                                  ],
                                ),
                              ),
                            ),
                            const SizedBox(height: 6),
                            const Text(
                              'Аватар (необязательно)',
                              textAlign: TextAlign.center,
                              style: TextStyle(
                                color: AppColors.textSecondary,
                                fontSize: 12,
                              ),
                            ),
                            const SizedBox(height: 16),
                            TextFormField(
                              controller: _usernameCtrl,
                              autocorrect: false,
                              decoration: const InputDecoration(
                                labelText: 'Логин (@username)',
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
                                labelText: 'Ник (имя в чатах)',
                                prefixIcon: Icon(Icons.person_outline),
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
                                    color: AppColors.danger, fontSize: 13),
                              ),
                            ],
                            const SizedBox(height: 20),
                            GradientButton(
                              text: 'Создать аккаунт',
                              isLoading: _registering,
                              onPressed: _submitRegister,
                            ),
                          ],
                        ),
                      ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _TicketTextFormatter extends TextInputFormatter {
  @override
  TextEditingValue formatEditUpdate(
      TextEditingValue oldValue, TextEditingValue newValue) {
    final upper = newValue.text.toUpperCase().replaceAll(RegExp(r'\s+'), '');
    return TextEditingValue(
      text: upper,
      selection: TextSelection.collapsed(offset: upper.length),
    );
  }
}
