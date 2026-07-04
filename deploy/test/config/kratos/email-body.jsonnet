function(ctx) {
  to: ctx.recipient,
  template_type: ctx.template_type,
  recovery_code: if std.objectHas(ctx, 'recovery_code') then ctx.recovery_code else '',
  registration_code: if std.objectHas(ctx, 'registration_code') then ctx.registration_code else '',
  verification_code: if std.objectHas(ctx, 'verification_code') then ctx.verification_code else '',
  login_code: if std.objectHas(ctx, 'login_code') then ctx.login_code else '',
}
