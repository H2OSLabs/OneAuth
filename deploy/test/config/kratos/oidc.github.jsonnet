local claims = std.extVar('claims');

{
  identity: {
    traits: {
      email: claims.email,
      // GitHub login 作为 username
      username: if std.objectHas(claims, 'login') && claims.login != '' then claims.login else null,
      // GitHub name 作为 display_name（支持任意字符，如中文）
      display_name: if std.objectHas(claims, 'name') && claims.name != null && claims.name != '' then claims.name else null,
      name: {
        first: if std.objectHas(claims, 'name') && claims.name != null then claims.name else '',
        last: '',
      },
      avatar: if std.objectHas(claims, 'avatar_url') && claims.avatar_url != null then claims.avatar_url else null,
    },
    // GitHub 返回的邮箱视为已验证（GitHub 要求邮箱验证后才会通过 OAuth 返回）
    verified_addresses: if std.objectHas(claims, 'email') && claims.email != null && claims.email != '' then [
      {
        via: 'email',
        value: claims.email,
        verified: true,
      },
    ] else [],
  },
}
