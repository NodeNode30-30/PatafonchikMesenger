import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../core/theme/app_theme.dart';

/// Провайдер ставит звёздный фон на паузу при открытии полноэкранного просмотра фото/видео.
final mediaViewerOpenProvider = StateProviderImplNotifier.provider;

class MediaViewerStateNotifier extends Notifier<bool> {
  @override
  bool build() => false;

  void setOpen(bool open) => state = open;
}

class StateProviderImplNotifier {
  static final provider = NotifierProvider<MediaViewerStateNotifier, bool>(
    MediaViewerStateNotifier.new,
  );
}

class _Star {
  final double x; // 0..1
  final double y; // 0..1
  final double radius; // 0.6..2.2 px
  final double phase;
  final double speed;
  final double baseAlpha;
  final Color tint;

  const _Star({
    required this.x,
    required this.y,
    required this.radius,
    required this.phase,
    required this.speed,
    required this.baseAlpha,
    required this.tint,
  });
}

class _ShootingStar {
  final double startTimeSec;
  final double durationSec;
  final double startX;
  final double startY;
  final double angleRad;
  final double length;

  const _ShootingStar({
    required this.startTimeSec,
    required this.durationSec,
    required this.startX,
    required this.startY,
    required this.angleRad,
    required this.length,
  });
}

class StarryBackground extends ConsumerStatefulWidget {
  final Widget child;

  const StarryBackground({super.key, required this.child});

  @override
  ConsumerState<StarryBackground> createState() => _StarryBackgroundState();
}

class _StarryBackgroundState extends ConsumerState<StarryBackground>
    with SingleTickerProviderStateMixin, WidgetsBindingObserver {
  late final Ticker _ticker;
  final ValueNotifier<double> _timeSec = ValueNotifier<double>(0.0);

  late List<_Star> _stars;
  _ShootingStar? _shootingStar;
  double _nextShootingStarAt = 9.0;
  int _lastTickMs = 0;
  int _lastPaintMs = 0;
  double _accumulatedSec = 0.0;
  bool _appPaused = false;
  bool _initializedStars = false;

  final math.Random _rng = math.Random(4207);

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _ticker = createTicker(_onTick);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (!_initializedStars) {
      _initializedStars = true;
      final size = MediaQuery.sizeOf(context);
      final dpr = MediaQuery.devicePixelRatioOf(context);
      // На небольших/слабых экранах рисуем меньше звёзд для стабильных 60 fps.
      final starCount = (size.shortestSide < 360 || dpr < 2.0) ? 45 : 70;
      _stars = _generateStars(starCount);
    }
    _syncTickerState();
  }

  List<_Star> _generateStars(int count) {
    const tints = [
      Color(0xFFE8ECFF),
      Color(0xFFD2DBFF),
      Color(0xFFB5CCFF),
      Color(0xFFCBB8FF),
    ];
    return List.generate(count, (i) {
      return _Star(
        x: _rng.nextDouble(),
        y: _rng.nextDouble(),
        radius: 0.6 + _rng.nextDouble() * 1.6,
        phase: _rng.nextDouble() * math.pi * 2,
        speed: 0.9 + _rng.nextDouble() * 2.1,
        baseAlpha: 0.35 + _rng.nextDouble() * 0.55,
        tint: tints[i % tints.length],
      );
    });
  }

  void _onTick(Duration elapsed) {
    final nowMs = elapsed.inMilliseconds;
    if (_lastTickMs == 0) {
      _lastTickMs = nowMs;
      return;
    }

    final dtMs = nowMs - _lastTickMs;
    _lastTickMs = nowMs;

    // Ограничиваем частоту перерисовки звёзд до ~30 fps (33 мс).
    if (nowMs - _lastPaintMs < 33) {
      return;
    }
    _lastPaintMs = nowMs;

    _accumulatedSec += dtMs / 1000.0;

    // Редкая падающая звезда каждые 8–15 секунд.
    if (_shootingStar == null && _accumulatedSec >= _nextShootingStarAt) {
      _shootingStar = _ShootingStar(
        startTimeSec: _accumulatedSec,
        durationSec: 0.85,
        startX: 0.15 + _rng.nextDouble() * 0.65,
        startY: 0.05 + _rng.nextDouble() * 0.35,
        angleRad: 0.45 + _rng.nextDouble() * 0.35,
        length: 110 + _rng.nextDouble() * 70,
      );
      _nextShootingStarAt = _accumulatedSec + 8.0 + _rng.nextDouble() * 7.0;
    } else if (_shootingStar != null &&
        _accumulatedSec - _shootingStar!.startTimeSec >
            _shootingStar!.durationSec) {
      _shootingStar = null;
    }

    _timeSec.value = _accumulatedSec;
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    _appPaused = state == AppLifecycleState.paused ||
        state == AppLifecycleState.inactive ||
        state == AppLifecycleState.hidden;
    _syncTickerState();
  }

  void _syncTickerState() {
    if (!mounted) return;
    final reduceMotion = MediaQuery.disableAnimationsOf(context);
    final mediaOpen = ref.read(mediaViewerOpenProvider);
    final shouldRun = !_appPaused && !mediaOpen && !reduceMotion;

    if (shouldRun && !_ticker.isActive) {
      _lastTickMs = 0;
      _ticker.start();
    } else if (!shouldRun && _ticker.isActive) {
      _ticker.stop();
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _ticker.dispose();
    _timeSec.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    ref.listen<bool>(mediaViewerOpenProvider, (_, __) => _syncTickerState());
    final reduceMotion = MediaQuery.disableAnimationsOf(context);

    return Stack(
      fit: StackFit.expand,
      children: [
        RepaintBoundary(
          child: DecoratedBox(
            decoration: const BoxDecoration(
              gradient: AppColors.backgroundGradient,
            ),
            child: CustomPaint(
              painter: _StarryPainter(
                stars: _stars,
                timeNotifier: _timeSec,
                getShootingStar: () => _shootingStar,
                staticMode: reduceMotion,
              ),
              isComplex: true,
              willChange: !reduceMotion,
            ),
          ),
        ),
        widget.child,
      ],
    );
  }
}

class _StarryPainter extends CustomPainter {
  final List<_Star> stars;
  final ValueNotifier<double> timeNotifier;
  final _ShootingStar? Function() getShootingStar;
  final bool staticMode;

  final Paint _starPaint = Paint()..style = PaintingStyle.fill;
  final Paint _glowPaint = Paint()..style = PaintingStyle.fill;

  _StarryPainter({
    required this.stars,
    required this.timeNotifier,
    required this.getShootingStar,
    required this.staticMode,
  }) : super(repaint: timeNotifier);

  @override
  void paint(Canvas canvas, Size size) {
    final t = timeNotifier.value;

    // Лёгкая космическая туманность сверху
    final nebulaRect = Rect.fromLTWH(0, 0, size.width, size.height * 0.55);
    _glowPaint.shader = const RadialGradient(
      center: Alignment(0.6, -0.65),
      radius: 1.0,
      colors: [
        Color(0x1F7C5CFF),
        Color(0x0F3FA9FF),
        Colors.transparent,
      ],
    ).createShader(nebulaRect);
    canvas.drawRect(nebulaRect, _glowPaint);
    _glowPaint.shader = null;

    for (final s in stars) {
      final double alpha;
      if (staticMode) {
        alpha = s.baseAlpha;
      } else {
        final wave = 0.5 + 0.5 * math.sin(t * s.speed + s.phase);
        alpha = (s.baseAlpha * (0.35 + 0.65 * wave)).clamp(0.12, 1.0);
      }

      _starPaint.color = s.tint.withValues(alpha: alpha);
      final pos = Offset(s.x * size.width, s.y * size.height);
      canvas.drawCircle(pos, s.radius, _starPaint);

      if (s.radius > 1.75 && alpha > 0.72) {
        _starPaint.color = s.tint.withValues(alpha: alpha * 0.2);
        canvas.drawCircle(pos, s.radius * 2.2, _starPaint);
      }
    }

    if (!staticMode) {
      final meteor = getShootingStar();
      if (meteor != null) {
        final progress =
            ((t - meteor.startTimeSec) / meteor.durationSec).clamp(0.0, 1.0);
        if (progress > 0 && progress < 1) {
          final opacity = math.sin(progress * math.pi);
          final head = Offset(
            meteor.startX * size.width +
                math.cos(meteor.angleRad) * progress * 220,
            meteor.startY * size.height +
                math.sin(meteor.angleRad) * progress * 220,
          );
          final tail = Offset(
            head.dx - math.cos(meteor.angleRad) * meteor.length,
            head.dy - math.sin(meteor.angleRad) * meteor.length,
          );

          final meteorPaint = Paint()
            ..strokeWidth = 1.8
            ..strokeCap = StrokeCap.round
            ..shader = LinearGradient(
              colors: [
                Colors.white.withValues(alpha: 0.9 * opacity),
                AppColors.accentEnd.withValues(alpha: 0.45 * opacity),
                Colors.transparent,
              ],
            ).createShader(Rect.fromPoints(head, tail));

          canvas.drawLine(head, tail, meteorPaint);
          _starPaint.color = Colors.white.withValues(alpha: 0.95 * opacity);
          canvas.drawCircle(head, 2.0, _starPaint);
        }
      }
    }
  }

  @override
  bool shouldRepaint(covariant _StarryPainter oldDelegate) {
    return oldDelegate.staticMode != staticMode || oldDelegate.stars != stars;
  }
}
