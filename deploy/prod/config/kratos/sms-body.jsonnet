// 简化的 Kratos SMS Courier 模板
// 职责：只传递验证码和模板类型给 OneAuth
// OneAuth 负责调用阿里云 SMS 服务
function(ctx)
  // Kratos 将验证码放在 template_data 中
  local templateData = if std.objectHas(ctx, 'template_data') then ctx.template_data else {};
  
  // 从 template_data 中提取验证码（注意字段名是小写下划线格式）
  local code =
    if std.objectHas(templateData, 'registration_code') then templateData.registration_code
    else if std.objectHas(templateData, 'login_code') then templateData.login_code
    else if std.objectHas(templateData, 'recovery_code') then templateData.recovery_code
    else if std.objectHas(templateData, 'verification_code') then templateData.verification_code
    else '';

  {
    to: ctx.recipient,
    template_type: ctx.template_type,
    code: code,
  }
