// 登录方式类型
export type LoginType = 'password' | 'phone' | 'email';

// Token响应类型
export interface TokenResponse {
  access_token: string;
  refresh_token: string;
  expires_in: number;
  refresh_expires_in: number;
  token_type: string;
  id_token?: string;
  scope?: string;
}

// 登录表单数据类型
export interface PasswordLoginForm {
  username: string;
  password: string;
  remember?: boolean;
}

export interface PhoneLoginForm {
  phone: string;
  code: string;
}

export interface EmailLoginForm {
  email: string;
  code: string;
}

// 注册表单数据类型
export interface PhoneRegisterForm {
  phone: string;
  code: string;
  password: string;
  confirmPassword: string;
  username?: string;
  agree: boolean;
}

export interface EmailRegisterForm {
  email: string;
  code: string;
  password: string;
  confirmPassword: string;
  username?: string;
  agree: boolean;
}

// 验证码响应类型
export interface VerificationCodeResponse {
  success: boolean;
  message: string;
  expiresIn: number;
}

// 认证状态类型
export interface AuthState {
  isAuthenticated: boolean;
  accessToken: string | null;
  refreshToken: string | null;
  tokenExpiry: number | null;
  login: (tokens: TokenResponse) => void;
  logout: () => void;
  updateAccessToken: (token: string, expiresIn: number) => void;
}
