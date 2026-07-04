local claims = std.extVar('claims');

// 从邮箱提取 username（直接使用邮箱前缀，无需替换字符）
local extractUsername(email) =
  local parts = std.split(email, '@');
  local localPart = parts[0];
  // ✅ 新 pattern ^[a-zA-Z0-9._-]+$ 支持 . 和 -，直接使用邮箱前缀
  localPart;

{
  identity: {
    traits: {
      email: claims.email,
      // 自动生成符合规则的 username（从邮箱前缀提取）
      username: extractUsername(claims.email),
      // 使用 Google 提供的 name 作为 display_name（支持任意字符）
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
