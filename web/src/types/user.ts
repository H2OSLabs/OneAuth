// 用户信息类型
export interface UserInfo {
  sub: string;
  email?: string;
  email_verified?: boolean;
  name?: string;
  preferred_username?: string;
  given_name?: string;
  family_name?: string;
  phone_number?: string;
  phone_verified?: boolean;
}

// 用户创建请求类型
export interface CreateUserRequest {
  username: string;
  email?: string;
  emailVerified?: boolean;
  enabled: boolean;
  attributes?: Record<string, string>;
  credentials?: Array<{
    type: string;
    value: string;
    temporary: boolean;
  }>;
}
