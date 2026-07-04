import { parsePhoneNumberFromString, type CountryCode } from 'libphonenumber-js';

// 手机号验证（国际通用，默认中国）
export function validatePhone(phone: string, defaultCountry: CountryCode = 'CN'): boolean {
  if (!phone) return false;
  const parsed = parsePhoneNumberFromString(phone, defaultCountry);
  return parsed?.isValid() ?? false;
}

// 将任意格式手机号规范化为 E.164 格式（国际通用）
// 支持: "13800138000" / "+8613800138000" / "008613800138000" / "+1 650-253-0000"
// 默认国家: CN（中国），可通过 defaultCountry 切换
export function normalizePhone(phone: string, defaultCountry: CountryCode = 'CN'): string {
  if (!phone) return phone;
  const raw = phone.trim();
  if (!raw) return raw;

  const parsed = parsePhoneNumberFromString(raw, defaultCountry);
  if (parsed?.isValid()) {
    return parsed.format('E.164');
  }

  // fallback: 无法解析时，尝试基础拼接（兼容旧行为）
  let digits = raw.replace(/[^0-9+]/g, '');
  if (digits.startsWith('+')) return digits;
  digits = digits.replace(/^0+/, '');
  return `+86${digits}`;
}

// 将 E.164 格式显示为本地格式（如 +8613800138000 → 138 0013 8000）
export function formatPhoneNational(phone: string, defaultCountry: CountryCode = 'CN'): string {
  if (!phone) return phone;
  const parsed = parsePhoneNumberFromString(phone, defaultCountry);
  if (parsed) return parsed.formatNational();
  return phone;
}

// 将 E.164 格式显示为国际格式（如 +8613800138000 → +86 138 0013 8000）
export function formatPhoneInternational(phone: string, defaultCountry: CountryCode = 'CN'): string {
  if (!phone) return phone;
  const parsed = parsePhoneNumberFromString(phone, defaultCountry);
  if (parsed) return parsed.formatInternational();
  return phone;
}

// 邮箱验证
export function validateEmail(email: string): boolean {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return emailRegex.test(email);
}

// 密码强度验证
export interface PasswordValidation {
  isValid: boolean;
  errors: string[];
}

export function validatePassword(password: string): PasswordValidation {
  const errors: string[] = [];

  if (password.length < 8) {
    errors.push('密码长度至少为8位');
  }

  if (password.length > 20) {
    errors.push('密码长度不能超过20位');
  }

  if (!/[a-z]/.test(password)) {
    errors.push('密码必须包含小写字母');
  }

  if (!/[A-Z]/.test(password)) {
    errors.push('密码必须包含大写字母');
  }

  if (!/\d/.test(password)) {
    errors.push('密码必须包含数字');
  }

  return {
    isValid: errors.length === 0,
    errors,
  };
}

// 用户名验证
export function validateUsername(username: string): boolean {
  // 3-20位字符，只能包含字母、数字、下划线，不能以数字开头
  const usernameRegex = /^[a-zA-Z_][a-zA-Z0-9_]{2,19}$/;
  return usernameRegex.test(username);
}

// 验证码验证
export function validateCode(code: string): boolean {
  // 6位数字
  const codeRegex = /^\d{6}$/;
  return codeRegex.test(code);
}

// 获取密码强度等级
export function getPasswordStrength(password: string): 'weak' | 'medium' | 'strong' {
  let strength = 0;

  if (password.length >= 8) strength++;
  if (password.length >= 12) strength++;
  if (/[a-z]/.test(password)) strength++;
  if (/[A-Z]/.test(password)) strength++;
  if (/\d/.test(password)) strength++;
  if (/[!@#$%^&*]/.test(password)) strength++;

  if (strength <= 2) return 'weak';
  if (strength <= 4) return 'medium';
  return 'strong';
}
