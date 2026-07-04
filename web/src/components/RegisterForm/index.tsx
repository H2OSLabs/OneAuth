import React, { useState, useEffect, useCallback } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { Button, Input, Form, message, Radio, Alert } from 'antd';
import {
  initRegistrationFlow,
  sendKratosRegistrationCode,
  submitRegistrationCode,
  extractErrors,
  setKratosPassword,
  friendlyErrorMessage,
  getGeneralError
} from '../../services/kratos';
import { normalizePhone, validatePhone } from '../../utils/validation';
import { kratosClient } from '../../services/kratos-sdk';
import { useAuthConfig } from '../../hooks/useAuthConfig';
import type { UIFeatures } from '../../types/ui-config';
import { ThemedLoading } from '../ThemedLoading';
import { createNavigatePathBuilder } from '../../utils/navigation';

type VerifyMethod = 'email' | 'phone';

interface RegisterFormProps {
  features?: UIFeatures;
}

export const RegisterForm: React.FC<RegisterFormProps> = ({ features }) => {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const [form] = Form.useForm();

  // 🎯 获取动态配置
  const authConfig = useAuthConfig('register', features);
  const { requireUsername, verifyMethod: configVerifyMethod, confirmPassword, requireName } = authConfig.register;

  // 构建保留必要参数的导航路径
  const buildNavigatePath = useCallback(
    (basePath: string, extraParams: Record<string, string> = {}) =>
      createNavigatePathBuilder(searchParams)(basePath, extraParams),
    [searchParams]
  );

  // Flow 状态
  const [flowId, setFlowId] = useState<string>('');
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);

  // 🎯 验证方式 (根据配置初始化)
  const [verifyMethod, setVerifyMethod] = useState<VerifyMethod>('email');
  // 验证方式锁定状态 (发送验证码后锁定，禁止切换)
  const [verifyMethodLocked, setVerifyMethodLocked] = useState(false);

  // OIDC 注册状态 (来自 Google/GitHub 等第三方登录)
  const [isOidcRegistration, setIsOidcRegistration] = useState(false);
  const [oidcProvider, setOidcProvider] = useState<string>('');

  // 验证码状态
  const [codeSent, setCodeSent] = useState(false);
  const [countdown, setCountdown] = useState(0);
  // 记录发送验证码时使用的 traits（Kratos 要求提交验证码时 traits 必须匹配）
  const [sentTraits, setSentTraits] = useState<any | null>(null);

  // 表单字段状态（用于控制发送验证码按钮的可用性）
  const [canSendCode, setCanSendCode] = useState(false);

  /**
   * 设置表单字段错误
   */
  const setFieldError = (fieldName: string, error: string) => {
    form.setFields([{ name: fieldName, errors: [friendlyErrorMessage(error)] }]);
  };

  /**
   * 处理 API 错误并设置到表单字段
   */
  const handleApiError = (error: any, primaryField: string): string => {
    const responseData = error.response?.data;
    const errors = extractErrors(responseData);
    const generalError = getGeneralError(responseData);
    const errorText = generalError || errors[0]?.text || error.message || '操作失败';
    const friendlyMsg = friendlyErrorMessage(errorText);
    setFieldError(primaryField, friendlyMsg);
    return friendlyMsg;
  };

  // 🎯 同步验证方式配置
  useEffect(() => {
    if (configVerifyMethod === 'both') {
      setVerifyMethod('email');
      setVerifyMethodLocked(false);
    } else {
      setVerifyMethod(configVerifyMethod as VerifyMethod);
      setVerifyMethodLocked(true);
    }
  }, [configVerifyMethod]);

  // 初始化注册流程
  useEffect(() => {
    const init = async () => {
      try {
        // ✅ 关键修复：优先从 URL 读取 flow ID（OIDC 重定向时会携带）
        const urlFlowId = searchParams.get('flow');
        // ✅ 从 URL 读取预填的邮箱/手机号（从登录页跳转时携带）
        const prefilledEmail = searchParams.get('email');
        const prefilledPhone = searchParams.get('phone');

        let flow;

        // 获取 return_to 参数
        const returnTo = searchParams.get('return_to');

        if (urlFlowId) {
          console.log('🔍 从 URL 获取 flow ID:', urlFlowId);
          // 从现有 flow 获取数据（OIDC 回调场景）
          const response = await kratosClient.getRegistrationFlow({ id: urlFlowId });
          flow = response.data;
        } else {
          console.log('🔍 创建新的注册 flow', { returnTo });
          // 创建新的 flow（常规注册场景）
          flow = await initRegistrationFlow(returnTo || undefined);
        }

        setFlowId(flow.id);

        console.log('📦 Registration Flow:', flow);
        console.log('📦 UI Nodes:', flow.ui.nodes);

        // ✅ 检查是否来自 OIDC (Google 登录等)
        // Kratos 会在 flow.ui.nodes 中预填充 OIDC 提供的数据
        // 尝试多种方式查找 OIDC 节点
        let oidcEmail: string | null = null;

        // 方式1: 查找 group=oidc 的节点
        const oidcNode = flow.ui.nodes.find((n: any) => n.group === 'oidc');
        if (oidcNode) {
          console.log('🔍 找到 OIDC 节点 (group=oidc):', oidcNode);
        }

        // 方式2: 查找 traits.email 节点并检查是否有预填充值
        const emailNode = flow.ui.nodes.find(
          (n: any) => n.attributes?.name === 'traits.email'
        );

        if (emailNode) {
          console.log('🔍 找到 Email 节点:', emailNode);
          if (emailNode.attributes && 'value' in emailNode.attributes && emailNode.attributes.value) {
            oidcEmail = emailNode.attributes.value as string;
            console.log('✅ Email 节点有预填充值:', oidcEmail);
          }
        }

        // 方式3: 检查 provider 字段（检测来自哪个 OIDC 提供商）
        const providerNode = flow.ui.nodes.find(
          (n: any) => n.attributes?.name === 'provider' && n.attributes?.value
        );
        const detectedProvider = providerNode?.attributes && 'value' in providerNode.attributes ? (providerNode.attributes.value || '') : '';

        if (providerNode) {
          console.log('🔍 检测到 OIDC Provider:', detectedProvider);
        }

        if (oidcEmail && typeof oidcEmail === 'string') {
          // 来自 OIDC，提取所有预填字段
          const email = oidcEmail;

          // 辅助函数：从 flow nodes 提取预填值
          const getNodeValue = (name: string): string => {
            const node = flow.ui.nodes.find((n: any) => n.attributes?.name === name);
            return node?.attributes && 'value' in node.attributes ? (node.attributes.value || '') : '';
          };

          const oidcDisplayName = getNodeValue('traits.display_name');
          const oidcFirstName = getNodeValue('traits.name.first');
          const oidcLastName = getNodeValue('traits.name.last');
          // username 建议值：从 flow nodes 取（若 mapper 有映射），否则用邮箱前缀
          const suggestedUsername = getNodeValue('traits.username') || email.split('@')[0];

          form.setFieldsValue({
            email,
            username: suggestedUsername,
            display_name: oidcDisplayName || '',
            firstName: oidcFirstName || '',
            lastName: oidcLastName || '',
          });

          // 标记为 OIDC 注册
          setIsOidcRegistration(true);
          setOidcProvider(detectedProvider);
          setVerifyMethod('email');
          setVerifyMethodLocked(true);

          const providerLabel = detectedProvider === 'github' ? 'GitHub' : detectedProvider === 'google' ? 'Google' : detectedProvider || 'OIDC';
          message.info(`已使用 ${providerLabel} 账号信息预填充，请确认并完成注册`);
          console.log('🔍 检测到 OIDC 注册流程', { provider: detectedProvider, email, username: suggestedUsername, firstName: oidcFirstName, lastName: oidcLastName });
        } else {
          console.log('❌ 未检测到 OIDC 邮箱预填充');

          // ✅ 从登录页跳转过来时的预填逻辑
          if (prefilledEmail) {
            console.log('🔍 从 URL 预填邮箱:', prefilledEmail);
            form.setFieldsValue({ email: prefilledEmail });
            setVerifyMethod('email');
            message.info('已为您填充邮箱地址，请完成注册');
          } else if (prefilledPhone) {
            console.log('🔍 从 URL 预填手机号:', prefilledPhone);
            form.setFieldsValue({ phone: prefilledPhone });
            setVerifyMethod('phone');
            message.info('已为您填充手机号，请完成注册');
          }
        }
      } catch (error: any) {
        console.error('初始化注册流程失败:', error);
        message.error('初始化失败，请刷新页面重试');
      } finally {
        setLoading(false);
      }
    };
    init();
  }, [form, searchParams]);

  // 检查必填字段是否都已填写
  const checkRequiredFields = () => {
    const password = form.getFieldValue('password');
    const confirmPasswordValue = form.getFieldValue('confirmPassword');
    const identifier = verifyMethod === 'email'
      ? form.getFieldValue('email')
      : form.getFieldValue('phone');

    // OIDC 注册时密码可选，只检查 identifier
    let passwordValid = false;
    if (isOidcRegistration) {
      passwordValid = true; // OIDC 注册不要求密码
    } else if (confirmPassword) {
      passwordValid = password && confirmPasswordValue && (password === confirmPasswordValue);
    } else {
      passwordValid = !!password;
    }

    const allFilled = passwordValid && identifier;
    setCanSendCode(!!allFilled);
  };

  // 发送验证码
  const handleSendCode = async () => {
    try {
      // ✅ 验证必填字段（邮箱/手机号，username 已改为可选）
      const fieldsToValidate = [];
      if (verifyMethod === 'email') {
        fieldsToValidate.push('email');
      } else {
        fieldsToValidate.push('phone');
      }

      await form.validateFields(fieldsToValidate);

      const identifier = verifyMethod === 'email'
        ? form.getFieldValue('email')
        : normalizePhone(form.getFieldValue('phone'));

      if (!identifier) {
        message.warning(`请先输入${verifyMethod === 'email' ? '邮箱' : '手机号'}`);
        return;
      }

      // 准备完整的 traits
      // 重要：发送验证码时的 traits 必须包含所有将来要保存的字段
      const traits: any = {};

      // ✅ username 可选，如果填写则添加
      const username = form.getFieldValue('username');
      if (username) {
        traits.username = username;
      }

      // ✅ display_name 可选，如果填写则添加
      const displayName = form.getFieldValue('display_name');
      if (displayName) {
        traits.display_name = displayName;
      }

      if (verifyMethod === 'email') {
        traits.email = form.getFieldValue('email');
      } else {
        traits.phone = normalizePhone(form.getFieldValue('phone'));
      }

      // 添加可选的备用联系方式（仅在邮箱为主通道时添加备用手机号）
      // 说明：如果主验证方式为手机号，发送验证码阶段不附加邮箱，避免 Kratos 优先使用 email 渠道
      if (verifyMethod === 'email') {
        const backupPhone = form.getFieldValue('phone');
        if (backupPhone) {
          traits.phone = normalizePhone(backupPhone);
        }
      }

      // 添加可选的姓名
      const firstName = form.getFieldValue('firstName');
      const lastName = form.getFieldValue('lastName');
      if (firstName || lastName) {
        traits.name = {
          first: firstName || '',
          last: lastName || '',
        };
      }

      console.log('🔍 发送验证码 - flowId:', flowId);
      console.log('🔍 发送验证码 - traits:', traits);

      // 调用 Kratos 发送验证码（只需要 traits，不需要 identifier）
      await sendKratosRegistrationCode(flowId, traits);
      // 保存发送时的 traits，后续提交验证码时必须与之匹配
      setSentTraits(traits);

      // ✅ 发送验证码成功后锁定验证方式，禁止切换
      setVerifyMethodLocked(true);

      message.success(`验证码已发送到${verifyMethod === 'email' ? '邮箱' : '手机'}`);
      setCodeSent(true);

      // 倒计时
      let count = 60;
      setCountdown(count);
      const timer = setInterval(() => {
        count--;
        setCountdown(count);
        if (count <= 0) {
          clearInterval(timer);
          setCodeSent(false);
        }
      }, 1000);
    } catch (error: any) {
      console.error('发送验证码失败:', error);
      const primaryField = verifyMethod === 'email' ? 'email' : 'phone';
      handleApiError(error, primaryField);
    }
  };

  // 提交注册
  const handleSubmit = async (values: any) => {
    if (!flowId) {
      message.error('注册流程未初始化，请刷新页面重试');
      return;
    }

    try {
      setSubmitting(true);

      // 🎯 如果不需要确认密码,自动填充确认密码字段
      if (!confirmPassword && values.password) {
        values.confirmPassword = values.password;
      }

      // 准备标识符
      const identifier = verifyMethod === 'email'
        ? values.email
        : normalizePhone(values.phone);

      // 准备 traits (用户属性)
      const traits: any = {};

      // 添加用户名 (如果有)
      if (values.username) {
        traits.username = values.username;
      }

      // 添加邮箱或手机号到 traits
      if (verifyMethod === 'email') {
        traits.email = values.email;
        if (values.phone) {
          traits.phone = normalizePhone(values.phone);
        }
      } else {
        // 主通道手机号：此时可以安全附加备用邮箱（不会改变已发送验证码渠道）
        traits.phone = normalizePhone(values.phone);
        if (values.email) {
          traits.email = values.email;
        }
      }

      // 添加姓名 (如果有)
      if (values.firstName || values.lastName) {
        traits.name = {
          first: values.firstName || '',
          last: values.lastName || '',
        };
      }

      // ✅ OIDC 注册：邮箱已验证，跳过验证码
      let response: any;

      if (isOidcRegistration) {
        console.log('🔍 OIDC 注册 - 直接提交，无需验证码');
        // OIDC 注册不需要验证码，直接提交 traits
        // 注意：这里实际上 Kratos 应该已经自动创建了用户
        // 如果还在注册页面，说明需要补充信息（如 username）
        response = await submitRegistrationCode(
          flowId,
          identifier,
          '', // OIDC 注册不需要验证码
          traits
        );
      } else {
        // 常规注册：需要验证码
        if (!sentTraits) {
          message.error('请先发送验证码');
          return;
        }

        console.log('🔍 提交注册 - 使用发送验证码时的 traits:', sentTraits);

        // 完成验证码注册（创建用户和 username）
        response = await submitRegistrationCode(
          flowId,
          identifier,
          values.code,
          sentTraits // 必须使用发送验证码时的 traits
        );
      }

      console.log('📥 Registration response:', response);
      const passwordValue = values.password;
      const identityId = response?.session?.identity?.id || response?.identity?.id;
      const hasActiveSession = !!response?.session?.id;

      // OIDC 注册且没填密码时，跳过密码设置
      if (passwordValue && identityId) {
        try {
          await setKratosPassword(passwordValue, identityId);
          message.success(hasActiveSession ? '注册成功，密码已设置，正在为您跳转...' : '注册成功，密码已设置。请登录。');
        } catch (err: any) {
          console.error('设置密码失败:', err);
          const warning = err?.response?.data?.message || err?.message || '密码未能设置，请稍后重试';
          message.warning(`注册成功，但${warning}`);
        }
      } else if (!passwordValue && isOidcRegistration) {
        message.success(hasActiveSession ? '注册成功，正在为您跳转...' : '注册成功，请使用第三方账号登录。');
      } else if (!identityId && passwordValue) {
        message.warning('注册成功，但未能获取账户信息，密码暂未设置。');
      } else {
        message.success('注册成功');
      }

      const targetPath = hasActiveSession ? buildNavigatePath('/') : buildNavigatePath('/login');
      const redirectDelay = hasActiveSession ? 800 : 1500;

      setTimeout(() => {
        navigate(targetPath, { replace: true });
      }, redirectDelay);

    } catch (error: any) {
      console.error('注册失败:', error);
      const responseData = error.response?.data;
      const errors = extractErrors(responseData);
      let errorMessage = errors[0]?.text
        || responseData?.message
        || responseData?.error?.message
        || error.message
        || '注册失败，请检查输入信息';

      // 特殊处理 username 相关错误
      if (errorMessage.includes('username')) {
        if (errorMessage.includes('already exists') || errorMessage.includes('conflict') || errorMessage.includes('已存在')) {
          setFieldError('username', '该用户名已被占用，请换一个');
          return;
        }
        if (errorMessage.includes('minLength') || errorMessage.includes('length must be')) {
          setFieldError('username', '用户名至少 3 个字符');
          return;
        }
      }

      // 特殊处理已存在的错误（邮箱/手机号）
      if (errorMessage.includes('already exists') ||
        errorMessage.includes('已存在') ||
        errorMessage.includes('conflict')) {
        errorMessage = `该${verifyMethod === 'email' ? '邮箱' : '手机号'}已被注册，请直接登录或使用其他${verifyMethod === 'email' ? '邮箱' : '手机号'}`;
      }

      // 设置到相应字段
      const primaryField = verifyMethod === 'email' ? 'email' : 'phone';
      setFieldError(primaryField, errorMessage);
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) {
    return <ThemedLoading message="加载中..." />;
  }

  return (
    <div className="register-form">
      <Form
        form={form}
        layout="vertical"
        onFinish={handleSubmit}
        onValuesChange={checkRequiredFields}
        autoComplete="off"
      >
        {/* 🎯 用户名 (配置要求时必填，OIDC 注册时始终显示但可选) */}
        {(requireUsername || isOidcRegistration) && (
          <Form.Item
            label={isOidcRegistration ? '用户名（可选）' : '用户名'}
            name="username"
            rules={[
              { required: requireUsername && !isOidcRegistration, message: '请输入用户名' },
              { min: 3, max: 30, message: '用户名长度3-30位' },
              { pattern: /^[a-zA-Z0-9._-]*$/, message: '只能包含字母、数字、点、下划线、连字符' },
            ]}
            tooltip="支持字母、数字、点、下划线、连字符，可用于登录"
          >
            <Input size="large" placeholder="用户名（如 john.doe）" />
          </Form.Item>
        )}


        {/* 密码输入 (OIDC 注册时可选) */}
        <Form.Item
          label={isOidcRegistration ? '密码（可选）' : '密码'}
          name="password"
          rules={[
            { required: !isOidcRegistration, message: '请输入密码' },
            { min: 8, message: '密码至少8位' },
          ]}
        >
          <Input.Password size="large" placeholder={isOidcRegistration ? '可选，不设置则仅通过第三方登录' : '••••••••'} />
        </Form.Item>

        {/* 🎯 确认密码 (根据配置显示，OIDC 注册时跟随密码可选) */}
        {confirmPassword && (
          <Form.Item
            label={isOidcRegistration ? '确认密码（可选）' : '确认密码'}
            name="confirmPassword"
            dependencies={['password']}
            rules={[
              { required: !isOidcRegistration, message: '请确认密码' },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue('password') === value) {
                    return Promise.resolve();
                  }
                  return Promise.reject(new Error('两次密码不一致'));
                },
              }),
            ]}
          >
            <Input.Password size="large" placeholder="••••••••" />
          </Form.Item>
        )}

        {/* 🎯 姓名 (根据配置显示，OIDC 注册时改为可选) */}
        {requireName && (
          <Form.Item label={isOidcRegistration ? '姓名（可选）' : '姓名'}>
            <div className="flex gap-2">
              <Form.Item
                name="lastName"
                noStyle
                rules={[{ required: requireName && !isOidcRegistration, message: '请输入姓' }]}
              >
                <Input placeholder="姓" size="large" className="flex-1" />
              </Form.Item>
              <Form.Item
                name="firstName"
                noStyle
                rules={[{ required: requireName && !isOidcRegistration, message: '请输入名' }]}
              >
                <Input placeholder="名" size="large" className="flex-1" />
              </Form.Item>
            </div>
          </Form.Item>
        )}

        {/* 🎯 验证方式选择 (仅在 both 模式下显示) */}
        {!isOidcRegistration && configVerifyMethod === 'both' && (
          <Form.Item label="验证方式">
            <Radio.Group
              value={verifyMethod}
              onChange={(e) => {
                setVerifyMethod(e.target.value);
                setCodeSent(false);
                setCountdown(0);
                // 切换验证方式后重新检查必填字段
                setTimeout(() => checkRequiredFields(), 0);
              }}
              size="large"
              buttonStyle="solid"
              disabled={verifyMethodLocked}
            >
              <Radio.Button value="email">邮箱验证</Radio.Button>
              <Radio.Button value="phone">手机验证</Radio.Button>
            </Radio.Group>
            {verifyMethodLocked && (
              <div className="text-xs text-gray-500 mt-1">
                验证码已发送，验证方式已锁定
              </div>
            )}
          </Form.Item>
        )}

        {/* OIDC 注册提示 */}
        {isOidcRegistration && (
          <Alert
            message={`${oidcProvider === 'github' ? 'GitHub' : oidcProvider === 'google' ? 'Google' : '第三方'} 账号注册`}
            description={`您正在使用 ${oidcProvider === 'github' ? 'GitHub' : oidcProvider === 'google' ? 'Google' : '第三方'} 账号注册，邮箱已验证，无需再次验证。`}
            type="info"
            showIcon
            className="mb-4"
          />
        )}

        {/* 邮箱或手机号输入 */}
        {verifyMethod === 'email' ? (
          <Form.Item
            label="邮箱地址"
            name="email"
            rules={[
              { required: true, message: '请输入邮箱' },
              { type: 'email', message: '邮箱格式不正确' },
            ]}
          >
            <Input
              size="large"
              placeholder="your@email.com"
              disabled={isOidcRegistration}  // ✅ OIDC 注册时禁用邮箱编辑
            />
          </Form.Item>
        ) : (
          <Form.Item
            label="手机号码"
            name="phone"
            rules={[
              { required: true, message: '请输入手机号' },
              {
                validator: (_, value) =>
                  !value || validatePhone(value) ? Promise.resolve() : Promise.reject('手机号格式不正确'),
              },
            ]}
          >
            <Input size="large" placeholder="13800138000" />
          </Form.Item>
        )}

        {/* ✅ 删除备用联系方式输入框 - 注册时只要求验证一个通道 */}

        {/* 验证码输入 - OIDC 注册时隐藏 */}
        {!isOidcRegistration && (
          <Form.Item label="验证码" required>
            <div className="flex gap-2">
              <Form.Item
                name="code"
                noStyle
                rules={[{ required: true, message: '请输入验证码' }]}
              >
                <Input size="large" placeholder="请输入验证码" className="flex-1" />
              </Form.Item>
              <Button
                size="large"
                onClick={handleSendCode}
                disabled={codeSent || !canSendCode}
              >
                {codeSent ? `${countdown}s` : '发送验证码'}
              </Button>
            </div>
          </Form.Item>
        )}

        {/* 提交按钮 */}
        <Button
          type="primary"
          htmlType="submit"
          block
          size="large"
          loading={submitting}
          className="mt-4"
        >
          {isOidcRegistration ? '完成注册' : '注册'}
        </Button>
      </Form>
    </div>
  );
};
