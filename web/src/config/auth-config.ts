/**
 * OneAuth 认证配置
 *
 * 定义登录和注册页面的默认配置
 * 可通过 URL 参数覆盖
 */

export interface LoginConfig {
  /** 启用的登录方式 */
  methods: ('password' | 'phone' | 'email')[];
  /** 是否显示社交登录 */
  enableSocial: boolean;
  /** 默认选中的登录方式 */
  defaultMethod: 'password' | 'phone' | 'email';
}

export interface RegisterConfig {
  /** 是否显示用户名字段 */
  requireUsername: boolean;
  /** 验证方式 */
  verifyMethod: 'email' | 'phone' | 'both';
  /** 是否需要确认密码 */
  confirmPassword: boolean;
  /** 是否显示姓名字段（姓、名） */
  requireName: boolean;
}

export interface AuthConfig {
  login: LoginConfig;
  register: RegisterConfig;
}

/**
 * 系统默认配置
 *
 * 当没有提供 URL 参数或 Hydra Client 配置时使用
 */
export const DEFAULT_AUTH_CONFIG: AuthConfig = {
  login: {
    // 默认启用所有登录方式
    methods: ['password', 'phone', 'email'],
    // 默认显示社交登录
    enableSocial: true,
    // 默认选中密码登录
    defaultMethod: 'password',
  },
  register: {
    // 默认显示用户名字段
    requireUsername: true,
    // 默认支持邮箱和手机验证
    verifyMethod: 'both',
    // 默认需要确认密码
    confirmPassword: true,
    // 默认显示姓名字段
    requireName: true,
  },
};
