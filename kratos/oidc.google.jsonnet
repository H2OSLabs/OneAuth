local claims = std.extVar('claims');

{
  identity: {
    traits: {
      email: claims.email,
      // 不映射 username —— 避免与已有用户冲突导致注册死循环
      display_name: if std.objectHas(claims, 'name') && claims.name != '' then claims.name else null,
      name: {
        first: if std.objectHas(claims, 'given_name') then claims.given_name else '',
        last: if std.objectHas(claims, 'family_name') then claims.family_name else '',
      },
      avatar: if std.objectHas(claims, 'picture') then claims.picture else null,
    },
    // 如果 Google 返回 email_verified: true，则自动标记邮箱为已验证
    verified_addresses: if std.objectHas(claims, 'email_verified') && claims.email_verified == true then [
      {
        via: 'email',
        value: claims.email,
        verified: true,
        // Kratos 会自动填充 verified_at 时间戳
      }
    ] else [],
  },
}
