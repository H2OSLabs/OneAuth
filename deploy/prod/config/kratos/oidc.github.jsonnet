local claims = std.extVar('claims');

{
  identity: {
    traits: {
      email: claims.email,
      // 不映射 username —— 避免与已有用户的 username 冲突导致注册死循环
      // GitHub login 存入 display_name（若用户没设置昵称）
      display_name: if std.objectHas(claims, 'name') && claims.name != null && claims.name != '' then claims.name
                    else if std.objectHas(claims, 'login') && claims.login != '' then claims.login
                    else null,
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
