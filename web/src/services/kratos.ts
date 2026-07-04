/**
 * Kratos 服务层 - 使用官方 @ory/kratos-client SDK
 */
import axios from 'axios';
import { kratosClient } from './kratos-sdk';
import { normalizePhone, validatePhone } from '../utils/validation';
import type {
  LoginFlow,
  RegistrationFlow,
  RecoveryFlow,
  SettingsFlow,
  VerificationFlow,
  Session,
  UpdateLoginFlowBody,
  UpdateRegistrationFlowBody,
  UpdateSettingsFlowBody,
  UpdateVerificationFlowBody,
} from '@ory/kratos-client';

/**
 * 自定义 API（SMS 等）
 */
export const oneAuthApi = axios.create({
  baseURL: '', // 使用相对路径
  withCredentials: true,
});

/**
 * CSRF Token 管理
 * 从 Kratos flow 响应中自动提取并缓存 CSRF token
 */
const csrfTokenCache = new Map<string, string>();

// 从 flow UI 节点中提取 CSRF token
export function extractCsrfToken(flow: any): string {
  if (!flow?.ui?.nodes) return '';

  const csrfNode = flow.ui.nodes.find(
    (node: any) => node.attributes?.name === 'csrf_token'
  );

  return csrfNode?.attributes?.value || '';
}

// 缓存 flow 的 CSRF token
export function cacheFlowCsrfToken(flowId: string, flow: any): string {
  const token = extractCsrfToken(flow);
  if (token && flowId) {
    csrfTokenCache.set(flowId, token);
  }
  return token;
}

// 获取缓存的 CSRF token
export function getCachedCsrfToken(flowId: string): string {
  return csrfTokenCache.get(flowId) || '';
}

// 清除缓存的 CSRF token
export function clearCsrfTokenCache(flowId: string) {
  csrfTokenCache.delete(flowId);
}

/**
 * Self-Service Login Flow
 */

// 通过 flow ID 获取已有的登录流程（如 AAL2 跳转后）
export async function getLoginFlowById(flowId: string): Promise<LoginFlow> {
  const response = await kratosClient.getLoginFlow({ id: flowId });
  return response.data;
}

// 提交 TOTP 验证码（AAL2 登录）
export async function submitLoginTOTP(flowId: string, totpCode: string) {
  const body: UpdateLoginFlowBody = {
    method: 'totp',
    totp_code: totpCode,
  } as any;

  const response = await kratosClient.updateLoginFlow({
    flow: flowId,
    updateLoginFlowBody: body,
  });
  return response.data;
}

// 初始化登录流程
export async function initLoginFlow(returnTo?: string, refresh?: boolean): Promise<LoginFlow> {
  console.log('🌐 [kratos.ts/initLoginFlow] 调用 Kratos API', { returnTo, refresh });
  const response = await kratosClient.createBrowserLoginFlow({
    returnTo,
    refresh,
  });
  console.log('✅ [kratos.ts/initLoginFlow] Kratos API 响应成功', {
    flowId: response.data?.id,
    status: response.status,
  });
  return response.data;
}

/**
 * 判断 identifier 是否像手机号（使用 libphonenumber 语义解析）
 */
function isLikelyPhone(identifier: string): boolean {
  if (!identifier || identifier.includes('@')) return false;
  return validatePhone(identifier);
}

// 提交登录（密码）
export async function submitLoginPassword(
  flowId: string,
  identifier: string,
  password: string
) {
  // 智能判断：如果像手机号，规范化为 E.164 格式
  let normalizedIdentifier = identifier;
  if (isLikelyPhone(identifier)) {
    normalizedIdentifier = normalizePhone(identifier);
    console.log('📱 [submitLoginPassword] 检测到手机号，规范化:', identifier, '->', normalizedIdentifier);
  }

  const body: UpdateLoginFlowBody = {
    method: 'password',
    identifier: normalizedIdentifier,
    password,
  } as any;

  const response = await kratosClient.updateLoginFlow({
    flow: flowId,
    updateLoginFlowBody: body,
  });
  return response.data;
}

// 提交登录（验证码）
export async function submitLoginCode(
  flowId: string,
  identifier: string,
  code: string
) {
  const body: UpdateLoginFlowBody = {
    method: 'code',
    identifier,
    code,
  } as any;

  const response = await kratosClient.updateLoginFlow({
    flow: flowId,
    updateLoginFlowBody: body,
  });
  return response.data;
}

// 初始化 code 登录流程
export async function initCodeLogin(returnTo?: string) {
  const response = await kratosClient.createBrowserLoginFlow({
    returnTo,
    aal: 'aal1',
  });
  return response.data;
}

// 发送 Kratos code 登录验证码
export async function sendKratosLoginCode(flowId: string, identifier: string) {
  console.log('📤 发送登录验证码请求:', {
    flowId,
    identifier
  });

  const body: UpdateLoginFlowBody = {
    method: 'code',
    identifier,
  } as any;

  const response = await kratosClient.updateLoginFlow({
    flow: flowId,
    updateLoginFlowBody: body,
  });

  console.log('✅ 登录验证码响应:', response.data);
  return response.data;
}

/**
 * 使用 Kratos code 方法自动登录（用于 SMS 验证后）
 * 适用于 Kratos v1.3，避免使用已移除的 Admin API
 * 
 * @param phone 手机号 (E.164 format)
 * @param returnTo 登录成功后跳转的路径
 * @returns session 数据
 */
export async function autoLoginWithCode(phone: string, returnTo: string = '/') {
  // 1. 初始化 Kratos login flow
  const loginFlow = await initCodeLogin(returnTo);

  // 2. 请求 Kratos 发送验证码到手机号
  await sendKratosLoginCode(loginFlow.id, phone);

  // 3. 由于我们的 SMS 已经验证过，我们需要使用自定义的验证码
  // 这里返回 flow 信息，让前端可以提交验证码
  return {
    flowId: loginFlow.id,
    needCode: true,
    message: 'Kratos login flow initiated, code sent',
  };
}

// 发送验证码（邮箱）
export async function sendLoginCode(flowId: string, email: string) {
  const body: UpdateLoginFlowBody = {
    method: 'code',
    identifier: email,
  } as any;

  const response = await kratosClient.updateLoginFlow({
    flow: flowId,
    updateLoginFlowBody: body,
  });
  return response.data;
}

/**
 * Self-Service Registration Flow
 */

// 初始化注册流程
export async function initRegistrationFlow(returnTo?: string): Promise<RegistrationFlow> {
  const response = await kratosClient.createBrowserRegistrationFlow({
    returnTo,
  });
  return response.data;
}

// 发送注册验证码
export async function sendKratosRegistrationCode(
  flowId: string,
  traits: any
) {
  // 规范化手机号（若存在），避免因缺少 + 导致 Kratos 不识别为 SMS 渠道
  const normalizedTraits = { ...traits };
  if (normalizedTraits?.phone) {
    try {
      normalizedTraits.phone = normalizePhone(normalizedTraits.phone);
    } catch (e) {
      console.warn('normalizePhone failed, using raw phone:', e);
    }
  }

  const requestData: UpdateRegistrationFlowBody = {
    method: 'code',
    traits: normalizedTraits,
  } as any;

  console.log('📤 发送注册验证码请求:', {
    flowId,
    traits
  });

  const response = await kratosClient.updateRegistrationFlow({
    flow: flowId,
    updateRegistrationFlowBody: requestData,
  });

  console.log('✅ 注册验证码响应:', {
    status: response.status,
  });
  return response.data;
}

// 提交注册（使用验证码）
export async function submitRegistrationCode(
  flowId: string,
  _identifier: string,
  code: string,
  traits?: any,
  password?: string
) {
  const data: any = {
    method: 'code',
    traits: traits || {},
    code,
  };

  if (password) {
    data.password = password;
  }

  const response = await kratosClient.updateRegistrationFlow({
    flow: flowId,
    updateRegistrationFlowBody: data as UpdateRegistrationFlowBody,
  });
  return response.data;
}

/**
 * Recovery Code 方法
 */

/**
 * 自定义 SMS API（与 OneAuth 后端集成）
 */

// 发送手机验证码
// 已弃用：请使用 sendPhoneRecoveryCode
// @deprecated Use sendPhoneRecoveryCode for recovery purpose
export async function sendSMSCode(phone: string, purpose: 'login' | 'registration' | 'recovery' = 'login') {
  if (purpose === 'recovery') {
    console.warn('sendSMSCode with purpose="recovery" is deprecated. Use sendPhoneRecoveryCode instead.');
    return sendPhoneRecoveryCode(phone);
  }
  const response = await oneAuthApi.post('/api/sms/send', {
    phone,
    purpose,
  });
  return response.data;
}

// 已弃用：请使用 verifyPhoneRecoveryCode
// @deprecated Use verifyPhoneRecoveryCode for recovery purpose
export async function verifySMSCode(phone: string, code: string, purpose: 'login' | 'registration' | 'recovery' = 'login') {
  if (purpose === 'recovery') {
    console.warn('verifySMSCode with purpose="recovery" is deprecated. Use verifyPhoneRecoveryCode instead.');
    throw new Error('Please use verifyPhoneRecoveryCode for recovery flow');
  }
  const response = await oneAuthApi.post('/api/sms/verify', {
    phone,
    code,
    purpose,
  });
  return response.data;
}

/**
 * 手机号密码恢复 API（安全封装）
 */

// 发起手机号密码恢复（发送验证码）
export async function sendPhoneRecoveryCode(phone: string) {
  const response = await oneAuthApi.post('/api/recovery/phone/init', {
    phone,
  });
  return response.data;
}

// 验证手机号密码恢复（验证码 + 新密码）
export async function verifyPhoneRecoveryCode(phone: string, code: string, newPassword: string) {
  const response = await oneAuthApi.post('/api/recovery/phone/verify', {
    phone,
    code,
    new_password: newPassword,
  });
  return response.data;
}

// 提交注册（密码方式）
export async function submitRegistration(
  flowId: string,
  traits: {
    email?: string;
    phone?: string;
    username?: string;
    password: string;
    name?: { first: string; last: string };
  }
) {
  const phoneForKratos = traits.phone ? normalizePhone(traits.phone) : undefined;

  const body: UpdateRegistrationFlowBody = {
    method: 'password',
    password: traits.password,
    traits: {
      ...(traits.email && { email: traits.email }),
      ...(phoneForKratos && { phone: phoneForKratos }),
      username: traits.username || traits.email || traits.phone,
      ...(traits.name && { name: traits.name }),
    },
  } as any;

  const response = await kratosClient.updateRegistrationFlow({
    flow: flowId,
    updateRegistrationFlowBody: body,
  });
  return response.data;
}

/**
 * Session Management
 */

// 获取当前会话
export async function whoami(): Promise<Session | null> {
  try {
    const response = await kratosClient.toSession();
    return response.data;
  } catch (error) {
    if (axios.isAxiosError(error) && error.response?.status === 401) {
      return null;
    }
    throw error;
  }
}

// 登出
export async function logout(): Promise<void> {
  try {
    // 第一步：创建登出流程，获取 logout token
    const flowResponse = await kratosClient.createBrowserLogoutFlow();
    const logoutToken = flowResponse.data.logout_token;

    if (logoutToken) {
      // 第二步：使用 token 执行登出
      await kratosClient.updateLogoutFlow({
        token: logoutToken,
      });

      // 登出成功后跳转到登录页（清除所有 URL 参数）
      window.location.href = '/login?logout=success';
    }
  } catch (error) {
    console.error('Logout failed:', error);
    // 即使失败也跳转到登录页（清除所有 URL 参数）
    window.location.href = '/login?logout=error';
  }
}

/**
 * Self-Service Recovery Flow
 */

// 初始化账号恢复流程
export async function initRecoveryFlow(): Promise<RecoveryFlow> {
  const response = await kratosClient.createBrowserRecoveryFlow();
  return response.data;
}

// 发送找回密码验证码（第一步：发送验证码）
export async function sendKratosRecoveryCode(flowId: string, identifier: string): Promise<RecoveryFlow> {
  const isPhone = !identifier.includes('@') && validatePhone(identifier);
  const val = isPhone ? normalizePhone(identifier) : identifier;

  const body: any = {
    method: 'code',
    // Kratos v25.4.0: 使用 email 字段，但可以传入手机号（E.164格式）
    // Kratos 会根据值的格式自动判断是发送邮件还是短信
    // 参考: https://www.ory.sh/docs/kratos/self-service/flows/account-recovery-password-reset
    email: val,
  };

  console.log('🔄 [sendKratosRecoveryCode] 发送验证码请求:', JSON.stringify(body, null, 2));

  const response = await kratosClient.updateRecoveryFlow({
    flow: flowId,
    updateRecoveryFlowBody: body,
  });
  return response.data;
}

// 提交恢复请求（发送验证码到邮箱或手机）- 别名函数
export async function submitRecovery(flowId: string, identifier: string): Promise<RecoveryFlow> {
  return sendKratosRecoveryCode(flowId, identifier);
}

// 提交恢复验证码（第二步：验证验证码）
export async function submitRecoveryCode(
  flowId: string,
  identifier: string,
  code: string
): Promise<RecoveryFlow> {
  const isPhone = !identifier.includes('@') && validatePhone(identifier);
  const val = isPhone ? normalizePhone(identifier) : identifier;

  const body: any = {
    method: 'code',
    code,
    // 包含标识符以便 Kratos 知道是哪个账户
    email: val,
  };

  console.log('🔄 [submitRecoveryCode] 提交验证码请求:', JSON.stringify(body, null, 2));

  const response = await kratosClient.updateRecoveryFlow({
    flow: flowId,
    updateRecoveryFlowBody: body,
  });
  return response.data;
}

/**
 * Self-Service Settings Flow
 */

// 初始化设置流程
export async function initSettingsFlow(): Promise<SettingsFlow> {
  const response = await kratosClient.createBrowserSettingsFlow();
  return response.data;
}

// 获取已存在的设置流程
export async function getSettingsFlow(flowId: string): Promise<SettingsFlow> {
  const response = await kratosClient.getSettingsFlow({
    id: flowId,
  });
  return response.data;
}

// 更新个人信息
export async function updateProfile(
  flowId: string,
  traits: {
    username?: string;
    name?: { first: string; last: string };
  }
): Promise<SettingsFlow> {
  const body: UpdateSettingsFlowBody = {
    method: 'profile',
    traits,
  } as any;

  const response = await kratosClient.updateSettingsFlow({
    flow: flowId,
    updateSettingsFlowBody: body,
  });
  return response.data;
}

// 修改密码
export async function changePassword(flowId: string, password: string): Promise<SettingsFlow> {
  const body: UpdateSettingsFlowBody = {
    method: 'password',
    password,
  } as any;

  const response = await kratosClient.updateSettingsFlow({
    flow: flowId,
    updateSettingsFlowBody: body,
  });
  return response.data;
}

// 批量更新个人信息（包括 display_name）
export async function updateProfileTraits(
  flowId: string,
  traits: {
    username?: string;
    display_name?: string;
    name?: { first: string; last: string };
    avatar?: string;
  }
): Promise<SettingsFlow> {
  const body: UpdateSettingsFlowBody = {
    method: 'profile',
    traits,
  } as any;

  const response = await kratosClient.updateSettingsFlow({
    flow: flowId,
    updateSettingsFlowBody: body,
  });
  return response.data;
}

// 修改邮箱（步骤 1: 更新 traits.email）
export async function updateEmail(
  flowId: string,
  email: string
): Promise<SettingsFlow> {
  const body: UpdateSettingsFlowBody = {
    method: 'profile',
    traits: {
      email,
    },
  } as any;

  const response = await kratosClient.updateSettingsFlow({
    flow: flowId,
    updateSettingsFlowBody: body,
  });
  return response.data;
}

// 修改手机号（步骤 1: 更新 traits.phone）
export async function updatePhone(
  flowId: string,
  phone: string
): Promise<SettingsFlow> {
  const body: UpdateSettingsFlowBody = {
    method: 'profile',
    traits: {
      phone,
    },
  } as any;

  const response = await kratosClient.updateSettingsFlow({
    flow: flowId,
    updateSettingsFlowBody: body,
  });
  return response.data;
}

// 设置当前登录身份的密码（使用 OneAuth API 调用 Kratos Admin）
export async function setKratosPassword(password: string, identityId?: string) {
  const response = await oneAuthApi.post('/api/kratos/set-password', {
    password,
    ...(identityId ? { identityId } : {}),
  });
  return response.data;
}

/**
 * Self-Service Verification Flow
 */

// 初始化验证流程
export async function initVerificationFlow(): Promise<VerificationFlow> {
  const response = await kratosClient.createBrowserVerificationFlow();
  return response.data;
}

// 提交验证
export async function submitVerification(flowId: string, email: string, code?: string): Promise<VerificationFlow> {
  const body: UpdateVerificationFlowBody = code ? {
    method: 'code',
    code,
  } : {
    method: 'code',
    email,
  } as any;

  const response = await kratosClient.updateVerificationFlow({
    flow: flowId,
    updateVerificationFlowBody: body as any,
  });
  return response.data;
}

// 发送邮箱验证码
export async function sendEmailVerification(email: string): Promise<VerificationFlow> {
  const flow = await initVerificationFlow();

  const body: UpdateVerificationFlowBody = {
    method: 'code',
    email,
  } as any;

  const response = await kratosClient.updateVerificationFlow({
    flow: flow.id,
    updateVerificationFlowBody: body,
  });

  return response.data;
}

// 验证邮箱
export async function verifyEmail(flowId: string, code: string): Promise<VerificationFlow> {
  const body: UpdateVerificationFlowBody = {
    method: 'code',
    code,
  } as any;

  const response = await kratosClient.updateVerificationFlow({
    flow: flowId,
    updateVerificationFlowBody: body,
  });

  return response.data;
}

// 发送手机验证码
export async function sendPhoneVerification(phone: string): Promise<VerificationFlow> {
  const flow = await initVerificationFlow();

  const body: UpdateVerificationFlowBody = {
    method: 'code',
    phone,
  } as any;

  const response = await kratosClient.updateVerificationFlow({
    flow: flow.id,
    updateVerificationFlowBody: body,
  });

  return response.data;
}

// 验证手机号
export async function verifyPhone(flowId: string, code: string): Promise<VerificationFlow> {
  const body: UpdateVerificationFlowBody = {
    method: 'code',
    code,
  } as any;

  const response = await kratosClient.updateVerificationFlow({
    flow: flowId,
    updateVerificationFlowBody: body,
  });

  return response.data;
}

/**
 * 错误处理
 */
export interface KratosError {
  id: string;
  text: string;
  type?: string;
  context?: Record<string, any>;
}

export function extractErrors(flow: any): KratosError[] {
  const errors: KratosError[] = [];

  // Flow 级别错误
  if (flow.ui?.messages) {
    errors.push(...flow.ui.messages);
  }

  // 字段级别错误
  if (flow.ui?.nodes) {
    flow.ui.nodes.forEach((node: any) => {
      if (node.messages) {
        errors.push(...node.messages);
      }
    });
  }

  return errors;
}

/**
 * 将 Kratos API 错误映射到表单字段
 * 用于 Ant Design Form 的字段级错误显示
 *
 * @param flow - Kratos API 返回的 flow 对象或错误响应
 * @returns 字段名到错误消息的映射，'_general' 表示通用错误
 */
export function mapErrorsToFields(flow: any): Record<string, string> {
  const fieldErrors: Record<string, string> = {};

  if (!flow) return fieldErrors;

  // 字段级别错误 - 从 nodes 中提取
  if (flow.ui?.nodes) {
    flow.ui.nodes.forEach((node: any) => {
      if (node.messages?.length > 0 && node.attributes?.name) {
        const fieldName = node.attributes.name;
        // 过滤错误类型的消息
        const errorMessages = node.messages.filter((m: any) => m.type === 'error');
        if (errorMessages.length > 0) {
          fieldErrors[fieldName] = errorMessages[0].text;
        }
      }
    });
  }

  // Flow 级别错误 - 映射到 '_general' 键
  if (flow.ui?.messages?.length > 0) {
    const errorMessages = flow.ui.messages.filter((m: any) => m.type === 'error');
    if (errorMessages.length > 0) {
      fieldErrors['_general'] = errorMessages[0].text;
    }
  }

  return fieldErrors;
}

/**
 * 错误消息友好化映射
 * 将 Kratos 英文错误消息转换为中文友好提示
 */
export function friendlyErrorMessage(message: string): string {
  const errorMap: Record<string, string> = {
    // 登录相关
    'The provided credentials are invalid, check for spelling mistakes in your password or username, email address, or phone number.':
      '账号或密码错误，请检查输入',
    'Could not find a strategy to sign you in with. Are you trying to sign in with a password?':
      '登录方式无效，请使用密码登录',
    'Could not find a strategy to log you in with. Did you fill out the form correctly?':
      '账号不存在或未设置该登录方式',
    'An account with the same identifier (email, phone, username, ...) exists already.':
      '该账号已被注册',
    'The provided traits do not match the required format':
      '输入格式不正确',

    // 验证码相关
    'The recovery code is invalid or has already been used':
      '验证码无效或已使用',
    'The verification code is invalid or has already been used':
      '验证码无效或已使用',
    'The code has expired':
      '验证码已过期',

    // 密码相关
    'The password can not be used because':
      '密码不符合要求',
    'password can not be empty':
      '密码不能为空',
    'password must be at least 8 characters':
      '密码至少需要8个字符',

    // 通用
    'Request was already handled':
      '请求已处理，请刷新重试',
    'The request was submitted too often':
      '请求过于频繁，请稍后重试',
  };

  // 精确匹配
  if (errorMap[message]) {
    return errorMap[message];
  }

  // 模糊匹配
  for (const [key, value] of Object.entries(errorMap)) {
    if (message.toLowerCase().includes(key.toLowerCase())) {
      return value;
    }
  }

  return message;
}

/**
 * 将 Kratos 错误映射到表单字段并友好化消息
 * 返回可直接用于 form.setFields() 的数组格式
 */
export function mapErrorsToFormFields(
  flow: any,
  fieldMapping?: Record<string, string>
): { name: string; errors: string[] }[] {
  const fieldErrors = mapErrorsToFields(flow);
  const result: { name: string; errors: string[] }[] = [];

  for (const [field, error] of Object.entries(fieldErrors)) {
    if (field === '_general') continue;

    // 应用字段名映射（如 'identifier' -> 'username'）
    const mappedField = fieldMapping?.[field] || field;
    result.push({
      name: mappedField,
      errors: [friendlyErrorMessage(error)],
    });
  }

  return result;
}

/**
 * 获取通用错误消息（非字段级错误）
 */
export function getGeneralError(flow: any): string | null {
  const fieldErrors = mapErrorsToFields(flow);
  if (fieldErrors['_general']) {
    return friendlyErrorMessage(fieldErrors['_general']);
  }
  return null;
}
