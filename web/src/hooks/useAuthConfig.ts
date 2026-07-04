/**
 * useAuthConfig Hook
 *
 * 解析 URL 参数中的认证配置
 * 支持登录页和注册页的动态配置
 */

import { useSearchParams } from 'react-router-dom';
import { useMemo } from 'react';
import type { AuthConfig } from '../config/auth-config';
import { DEFAULT_AUTH_CONFIG } from '../config/auth-config';
import type { UIFeatures } from '../types/ui-config';

/**
 * 解析布尔值参数
 * @param value URL 参数值
 * @returns boolean 或 null（未提供参数）
 */
function parseBooleanParam(value: string | null): boolean | null {
  if (value === null) return null;
  return value === 'true' || value === '1';
}

/**
 * 解析登录方式参数
 * @param value URL 参数值（逗号分隔）
 * @returns 登录方式数组
 */
function parseLoginMethods(value: string | null): ('password' | 'phone' | 'email')[] | null {
  if (!value) return null;

  const methods = value.split(',').map((m) => m.trim());
  const validMethods = methods.filter((m) =>
    ['password', 'phone', 'email'].includes(m)
  ) as ('password' | 'phone' | 'email')[];

  return validMethods.length > 0 ? validMethods : null;
}

/**
 * 验证配置合法性
 * @param config 配置对象
 * @returns 验证后的配置（新对象）
 */
function validateConfig(config: AuthConfig): AuthConfig {
  // 检查是否需要修改，避免不必要的对象创建
  let needsUpdate = false;
  let newMethods = config.login.methods;
  let newDefaultMethod = config.login.defaultMethod;
  let newVerifyMethod = config.register.verifyMethod;

  // 登录配置验证
  if (config.login.methods.length === 0) {
    console.warn('⚠️ [useAuthConfig] 至少需要一种登录方式，回退到默认配置');
    newMethods = [...DEFAULT_AUTH_CONFIG.login.methods];
    needsUpdate = true;
  }

  // 确保默认登录方式在启用的方式中
  if (!newMethods.includes(config.login.defaultMethod)) {
    console.warn(
      `⚠️ [useAuthConfig] 默认登录方式 "${config.login.defaultMethod}" 未启用，自动选择第一个`
    );
    newDefaultMethod = newMethods[0];
    needsUpdate = true;
  }

  // 注册配置验证
  if (!['email', 'phone', 'both'].includes(config.register.verifyMethod)) {
    console.warn('⚠️ [useAuthConfig] 无效的验证方式，回退到邮箱验证');
    newVerifyMethod = 'email';
    needsUpdate = true;
  }

  // 只有在需要修改时才创建新对象
  if (needsUpdate) {
    return {
      login: {
        methods: newMethods,
        enableSocial: config.login.enableSocial,
        defaultMethod: newDefaultMethod,
      },
      register: {
        ...config.register,
        verifyMethod: newVerifyMethod,
      },
    };
  }

  // 配置有效，直接返回原对象
  return config;
}

/**
 * 解析 URL 参数中的认证配置
 *
 * @param page 页面类型（login 或 register）
 * @param serverFeatures 服务端动态配置的功能特性（可选）
 * @returns 认证配置对象
 *
 * @example
 * // 登录页使用
 * const config = useAuthConfig('login', serverFeatures);
 */
export function useAuthConfig(page: 'login' | 'register', serverFeatures?: UIFeatures): AuthConfig {
  console.log('🪝 [useAuthConfig Hook] Called', { page, hasServerFeatures: !!serverFeatures, features: serverFeatures });
  const [searchParams] = useSearchParams();

  // 提取具体的参数值作为依赖（而不是整个 searchParams 对象）
  const loginMethodsParam = searchParams.get('login_methods');
  const enableSocialParam = searchParams.get('enable_social');
  const defaultMethodParam = searchParams.get('default_method');
  const requireUsernameParam = searchParams.get('require_username');
  const verifyMethodParam = searchParams.get('verify_method');
  const confirmPasswordParam = searchParams.get('confirm_password');
  const requireNameParam = searchParams.get('require_name');

  const config = useMemo(() => {
    // 从默认配置开始（深拷贝避免引用问题）
    const urlConfig: AuthConfig = {
      login: {
        methods: [...DEFAULT_AUTH_CONFIG.login.methods],
        enableSocial: DEFAULT_AUTH_CONFIG.login.enableSocial,
        defaultMethod: DEFAULT_AUTH_CONFIG.login.defaultMethod,
      },
      register: { ...DEFAULT_AUTH_CONFIG.register },
    };

    // 🌟 合并服务端配置 (Server > Default)
    if (serverFeatures) {
      console.log('🔌 [useAuthConfig] 收到服务端配置:', serverFeatures);

      // Login Features
      if (serverFeatures.login_methods?.length) {
        urlConfig.login.methods = [...serverFeatures.login_methods];
        console.log('  -> 应用登录方式:', urlConfig.login.methods);
      }
      if (serverFeatures.enable_social !== undefined) {
        urlConfig.login.enableSocial = serverFeatures.enable_social;
        console.log('  -> 应用社交登录:', urlConfig.login.enableSocial);
      }
      if (serverFeatures.default_method) {
        urlConfig.login.defaultMethod = serverFeatures.default_method;
        console.log('  -> 应用默认方式:', urlConfig.login.defaultMethod);
      }

      // Register Features
      if (serverFeatures.register_verify_method) {
        urlConfig.register.verifyMethod = serverFeatures.register_verify_method;
      }
      if (serverFeatures.register_confirm_password !== undefined) {
        urlConfig.register.confirmPassword = serverFeatures.register_confirm_password;
      }
      if (serverFeatures.register_require_username !== undefined) {
        urlConfig.register.requireUsername = serverFeatures.register_require_username;
      }
      if (serverFeatures.register_require_name !== undefined) {
        urlConfig.register.requireName = serverFeatures.register_require_name;
      }
    }

    // ========== 登录页参数解析 (URL > Server) ==========
    if (page === 'login') {
      // login_methods: 启用的登录方式
      const loginMethods = parseLoginMethods(loginMethodsParam);
      if (loginMethods) {
        urlConfig.login.methods = [...loginMethods];
        console.log('✅ [useAuthConfig] 登录方式:', loginMethods);
      }

      // enable_social: 是否显示社交登录
      const enableSocial = parseBooleanParam(enableSocialParam);
      if (enableSocial !== null) {
        urlConfig.login.enableSocial = enableSocial;
        console.log('✅ [useAuthConfig] 社交登录:', enableSocial);
      }

      // default_method: 默认选中的登录方式
      if (defaultMethodParam && ['password', 'phone', 'email'].includes(defaultMethodParam)) {
        urlConfig.login.defaultMethod = defaultMethodParam as 'password' | 'phone' | 'email';
        console.log('✅ [useAuthConfig] 默认登录方式:', defaultMethodParam);
      }
    }

    // ========== 注册页参数解析 ==========
    if (page === 'register') {
      // require_username: 是否显示用户名字段
      const requireUsername = parseBooleanParam(requireUsernameParam);
      if (requireUsername !== null) {
        urlConfig.register.requireUsername = requireUsername;
        console.log('✅ [useAuthConfig] 用户名字段:', requireUsername);
      }

      // verify_method: 验证方式
      if (verifyMethodParam && ['email', 'phone', 'both'].includes(verifyMethodParam)) {
        urlConfig.register.verifyMethod = verifyMethodParam as 'email' | 'phone' | 'both';
        console.log('✅ [useAuthConfig] 验证方式:', verifyMethodParam);
      }

      // confirm_password: 是否需要确认密码
      const confirmPassword = parseBooleanParam(confirmPasswordParam);
      if (confirmPassword !== null) {
        urlConfig.register.confirmPassword = confirmPassword;
        console.log('✅ [useAuthConfig] 确认密码:', confirmPassword);
      }

      // require_name: 是否显示姓名字段
      const requireName = parseBooleanParam(requireNameParam);
      if (requireName !== null) {
        urlConfig.register.requireName = requireName;
        console.log('✅ [useAuthConfig] 姓名字段:', requireName);
      }
    }

    // 验证配置合法性
    const validatedConfig = validateConfig(urlConfig);

    console.log(`📋 [useAuthConfig] ${page} 页面最终配置:`, validatedConfig);

    return validatedConfig;
  }, [
    page,
    loginMethodsParam,
    enableSocialParam,
    defaultMethodParam,
    requireUsernameParam,
    verifyMethodParam,
    confirmPasswordParam,
    requireNameParam,
    serverFeatures, // Add serverFeatures to dependency array
  ]);

  return config;
}
