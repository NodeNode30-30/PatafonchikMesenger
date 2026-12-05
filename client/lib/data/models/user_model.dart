class AppUser {
  final String id;
  final String username;
  final String displayName;
  final String role;
  final String bio;
  final String? birthday;
  final String? avatarUrl;
  final String? avatarThumbUrl;
  final bool isBanned;
  final String privacyLastSeen;
  final String privacyAvatar;
  final bool privacyReadReceipts;
  final DateTime? lastSeenAt;
  final bool isOnline;
  final DateTime createdAt;

  const AppUser({
    required this.id,
    required this.username,
    required this.displayName,
    required this.role,
    required this.bio,
    this.birthday,
    this.avatarUrl,
    this.avatarThumbUrl,
    this.isBanned = false,
    this.privacyLastSeen = 'everyone',
    this.privacyAvatar = 'everyone',
    this.privacyReadReceipts = true,
    this.lastSeenAt,
    this.isOnline = false,
    required this.createdAt,
  });

  bool get isAdmin => role == 'admin';

  factory AppUser.fromJson(Map<String, dynamic> json) {
    return AppUser(
      id: json['id'] as String,
      username: json['username'] as String,
      displayName: json['display_name'] as String,
      role: (json['role'] as String?) ?? 'user',
      bio: (json['bio'] as String?) ?? '',
      birthday: json['birthday'] as String?,
      avatarUrl: json['avatar_url'] as String?,
      avatarThumbUrl: json['avatar_thumb_url'] as String?,
      isBanned: (json['is_banned'] as bool?) ?? false,
      privacyLastSeen: (json['privacy_last_seen'] as String?) ?? 'everyone',
      privacyAvatar: (json['privacy_avatar'] as String?) ?? 'everyone',
      privacyReadReceipts: (json['privacy_read_receipts'] as bool?) ?? true,
      lastSeenAt: json['last_seen_at'] != null
          ? DateTime.tryParse(json['last_seen_at'] as String)
          : null,
      isOnline: (json['is_online'] as bool?) ?? false,
      createdAt: DateTime.tryParse((json['created_at'] as String?) ?? '') ??
          DateTime.now(),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'username': username,
      'display_name': displayName,
      'role': role,
      'bio': bio,
      'birthday': birthday,
      'avatar_url': avatarUrl,
      'avatar_thumb_url': avatarThumbUrl,
      'is_banned': isBanned,
      'privacy_last_seen': privacyLastSeen,
      'privacy_avatar': privacyAvatar,
      'privacy_read_receipts': privacyReadReceipts,
      'last_seen_at': lastSeenAt?.toIso8601String(),
      'is_online': isOnline,
      'created_at': createdAt.toIso8601String(),
    };
  }
}

class AuthTokens {
  final String accessToken;
  final String refreshToken;
  final DateTime expiresAt;

  const AuthTokens({
    required this.accessToken,
    required this.refreshToken,
    required this.expiresAt,
  });

  factory AuthTokens.fromJson(Map<String, dynamic> json) {
    return AuthTokens(
      accessToken: json['access_token'] as String,
      refreshToken: json['refresh_token'] as String,
      expiresAt: DateTime.parse(json['expires_at'] as String),
    );
  }
}
