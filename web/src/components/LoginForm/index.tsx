import React, { useState, useMemo, useEffect } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { Button, Input, Tabs, message, Divider, Form } from 'antd';
import {
  initLoginFlow,
  getLoginFlowById,
  submitLoginPassword,
  submitLoginCode,
  submitLoginTOTP,
  sendKratosLoginCode,
  extractErrors,
  friendlyErrorMessage,
  getGeneralError
} from '../../services/kratos';
import { normalizePhone } from '../../utils/validation';
import { SocialLogin } from '../SocialLogin';
import { useAuthConfig } from '../../hooks/useAuthConfig';
import type { UIFeatures } from '../../types/ui-config';
import { ThemedLoading } from '../ThemedLoading';

interface LoginFormProps {
  features?: UIFeatures;
}

export const LoginForm: React.FC<LoginFormProps> = ({ features }) => {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const loginChallenge = searchParams.get('login_challenge');

  // Form 实例
  const [passwordForm] = Form.useForm();
  const [phoneForm] = Form.useForm();
  const [emailForm] = Form.useForm();

  // 获取动态配置 (合并 server features)
  const authConfig = useAuthConfig('login', features);
  console.log('[LoginForm] 最终认证配置:', authConfig);
  const { methods, enableSocial, defaultMethod } = authConfig.login;

  const [activeTab, setActiveTab] = useState<'password' | 'phone' | 'email'>('password');
  const [submitting, setSubmitting] = useState(false);
  const [sessionCheckComplete, setSessionCheckComplete] = useState(false);
  const [hasExistingSession, setHasExistingSession] = useState(false);

  // 手机验证码状态
  const [smsCodeSent, setSmsCodeSent] = useState(false);
  const [smsCountdown, setSmsCountdown] = useState(0);

  // 邮箱验证码状态
  const [emailCodeSent, setEmailCodeSent] = useState(false);
  const [emailCountdown, setEmailCountdown] = useState(0);

  // TOTP 二次认证状态
  const [isTOTPRequired, setIsTOTPRequired] = useState(false);
  const [totpCode, setTotpCode] = useState('');
  const [totpSubmitting, setTotpSubmitting] = useState(false);

  // 同步默认登录方式
  useEffect(() => {
    setActiveTab(defaultMethod);
  }, [defaultMethod]);

  /**
   * 设置表单字段错误
   */
  const setFieldError = (form: ReturnType<typeof Form.useForm>[0], fieldName: string, error: string) => {
    form.setFields([{ name: fieldName, errors: [friendlyErrorMessage(error)] }]);
  };

  /**
   * 处理 API 错误并设置到表单字段
   */
  /**
   * 检查 Kratos 422 browser_location_change_required（如 AAL2/TOTP 跳转）
   * 返回 true 表示已处理（正在跳转），调用方应 return
   */
  const handleBrowserRedirect = (error: any): boolean => {
    if (error.response?.status === 422 && error.response?.data?.redirect_browser_to) {
      window.location.href = error.response.data.redirect_browser_to;
      return true;
    }
    return false;
  };

  const handleApiError = (
    form: ReturnType<typeof Form.useForm>[0],
    error: any,
    primaryField: string
  ): { isAccountNotFound: boolean; message: string } => {
    const responseData = error.response?.data;
    const errors = extractErrors(responseData);

    // 检测账号未注册
    const isAccountNotFound = errors.some((e) => String(e?.id) === '4000035' ||
      e?.text === 'This account does not exist or has not setup sign in with code.' ||
      e?.text?.includes('Could not find a strategy') // 策略错误通常意味着账号不存在或未配置对应登录方式
    );

    // 获取通用错误或字段错误
    const generalError = getGeneralError(responseData);
    const errorText = generalError || errors[0]?.text || '操作失败';
    const friendlyMsg = friendlyErrorMessage(errorText);

    // 设置到主字段
    setFieldError(form, primaryField, friendlyMsg);

    return { isAccountNotFound, message: friendlyMsg };
  };

  /**
   * 构建注册页 URL，保留当前登录页的 UI 定制参数
   */
  const buildRegisterUrl = (prefillParams: Record<string, string> = {}): string => {
    const registerParams = new URLSearchParams();

    Object.entries(prefillParams).forEach(([key, value]) => {
      if (value) registerParams.set(key, value);
    });

    if (authConfig.register.verifyMethod) registerParams.set('verify_method', authConfig.register.verifyMethod);
    if (authConfig.register.confirmPassword !== undefined) registerParams.set('confirm_password', String(authConfig.register.confirmPassword));
    if (authConfig.register.requireUsername !== undefined) registerParams.set('require_username', String(authConfig.register.requireUsername));
    if (authConfig.register.requireName !== undefined) registerParams.set('require_name', String(authConfig.register.requireName));

    // 透传重要参数：client_id 用于主题，login_challenge 用于 OAuth 流程
    const passthroughParams = ['return_to', 'mode', 'client_id', 'login_challenge'];
    passthroughParams.forEach(param => {
      const value = searchParams.get(param);
      if (value) registerParams.set(param, value);
    });

    return `/register?${registerParams.toString()}`;
  };

  // 登录成功后的处理
  const handleLoginSuccess = React.useCallback(async () => {
    const currentParams = new URLSearchParams(window.location.search);
    let currentChallenge = currentParams.get('login_challenge');
    const currentReturnTo = currentParams.get('return_to');

    if (!currentChallenge) {
      currentChallenge = sessionStorage.getItem('current_login_challenge');
    }

    if (currentChallenge) {
      try {
        const loginAcceptResponse = await fetch(`/api/hydra/login/accept?challenge=${currentChallenge}`, {
          method: 'POST',
          credentials: 'include',
        });

        if (!loginAcceptResponse.ok) {
          throw new Error('接受登录挑战失败');
        }

        const loginData = await loginAcceptResponse.json();
        sessionStorage.removeItem('current_login_challenge');
        window.location.href = loginData.redirect_to;
      } catch (error: any) {
        console.error('OAuth2 流程失败:', error);
        message.error('登录流程出错，请重试');
      }
    } else {
      if (currentReturnTo) {
        window.location.href = currentReturnTo;
      } else {
        if (window.opener && window.opener !== window) {
          try {
            window.opener.postMessage({ type: 'LOGIN_SUCCESS_GENERIC' }, '*');
            window.close();
          } catch (e) {
            console.warn('关闭弹窗失败:', e);
          }
        }
        navigate('/');
      }
    }
  }, [navigate]);

  const [flow, setFlow] = React.useState<any>(null);
  const [loading, setLoading] = React.useState(false);

  // 检查用户是否已登录
  React.useEffect(() => {
    if (loginChallenge) {
      sessionStorage.setItem('current_login_challenge', loginChallenge);
    }

    async function checkExistingSession() {
      if (sessionCheckComplete) return;

      try {
        const sessionResponse = await fetch('/sessions/whoami', { credentials: 'include' });
        if (sessionResponse.ok) {
          // 已登录
          setHasExistingSession(true);
          setSessionCheckComplete(true);
          await handleLoginSuccess();
          return;
        }
      } catch (error) {
        // whoami 失败，继续显示登录表单
      }

      setSessionCheckComplete(true);

      // 检查 URL 中是否已有 flow 参数（如 Kratos AAL2 重定向后）
      const urlFlowId = new URLSearchParams(window.location.search).get('flow');
      if (urlFlowId) {
        await loadExistingFlow(urlFlowId);
      } else {
        await initializeLoginFlow();
      }
    }

    async function loadExistingFlow(flowId: string) {
      try {
        setLoading(true);
        const flowData = await getLoginFlowById(flowId);
        // 检测是否为 TOTP 二次认证流程
        const hasTOTP = flowData.ui?.nodes?.some((n: any) => n.group === 'totp');
        if (hasTOTP) {
          setIsTOTPRequired(true);
        }
        setFlow(flowData);
        setLoading(false);
      } catch (error: any) {
        console.error('获取登录流程失败:', error);
        // flow 过期或无效，创建新的
        await initializeLoginFlow();
      }
    }

    async function initializeLoginFlow(refresh?: boolean) {
      try {
        setLoading(true);
        const flowData = await initLoginFlow(undefined, refresh);
        setFlow(flowData);
        setLoading(false);
      } catch (error: any) {
        // Kratos 422: 需要跳转（如 AAL2/TOTP）
        if (error.response?.status === 422 && error.response?.data?.redirect_browser_to) {
          window.location.href = error.response.data.redirect_browser_to;
          return;
        }
        const errorId = error.response?.data?.error?.id;
        if (errorId === 'session_already_available') {
          if (!refresh) {
            // 首次遇到 session_already_available，用 refresh=true 强制创建流程
            console.log('[LoginForm] session_already_available, retrying with refresh=true');
            await initializeLoginFlow(true);
            return;
          }
          // refresh=true 仍然失败，说明确实已登录，跳转
          setHasExistingSession(true);
          await handleLoginSuccess();
          return;
        }
        console.error('初始化登录流程失败:', error);
        message.error('加载登录页面失败');
        setLoading(false);
      }
    }

    checkExistingSession();
  }, [loginChallenge, sessionCheckComplete, handleLoginSuccess]);

  // 密码登录提交
  const handlePasswordLogin = async (values: { identifier: string; password: string }) => {
    if (!flow) return;

    try {
      setSubmitting(true);
      await submitLoginPassword(flow.id, values.identifier, values.password);
      message.success('登录成功');
      await handleLoginSuccess();
    } catch (error: any) {
      console.error('登录失败:', error);
      if (handleBrowserRedirect(error)) return;
      const errorId = error.response?.data?.error?.id;
      if (errorId === 'session_already_available') {
        message.info('您已登录，正在跳转...');
        await handleLoginSuccess();
        return;
      }
      handleApiError(passwordForm, error, 'identifier');
    } finally {
      setSubmitting(false);
    }
  };

  // 发送手机验证码
  const handleSendSMSCode = async () => {
    if (!flow) return;

    const phone = phoneForm.getFieldValue('phone');
    if (!phone) {
      setFieldError(phoneForm, 'phone', '请输入手机号');
      return;
    }

    try {
      const normalizedPhone = normalizePhone(phone);
      await sendKratosLoginCode(flow.id, normalizedPhone);

      setSmsCodeSent(true);
      message.success('验证码已发送');

      setSmsCountdown(60);
      const timer = setInterval(() => {
        setSmsCountdown((prev) => {
          if (prev <= 1) {
            clearInterval(timer);
            setSmsCodeSent(false);
            return 0;
          }
          return prev - 1;
        });
      }, 1000);
    } catch (error: any) {
      console.error('发送验证码失败:', error);
      const result = handleApiError(phoneForm, error, 'phone');

      if (result.isAccountNotFound) {
        const normalizedPhone = normalizePhone(phone);
        message.warning('该手机号尚未注册，正在跳转到注册页面');
        setTimeout(() => {
          navigate(buildRegisterUrl({ phone: normalizedPhone }));
        }, 1500);
      }
    }
  };

  // 手机验证码登录提交
  const handleSMSLogin = async (values: { phone: string; smsCode: string }) => {
    if (!flow) return;

    try {
      setSubmitting(true);
      const normalizedPhone = normalizePhone(values.phone);
      await submitLoginCode(flow.id, normalizedPhone, values.smsCode);

      message.success('登录成功');
      await handleLoginSuccess();
    } catch (error: any) {
      console.error('登录失败:', error);
      if (handleBrowserRedirect(error)) return;
      if (error.response?.data?.error?.id === 'session_already_available') {
        message.info('您已登录，正在跳转...');
        await handleLoginSuccess();
        return;
      }
      const result = handleApiError(phoneForm, error, 'smsCode');

      if (result.isAccountNotFound) {
        const normalizedPhone = normalizePhone(values.phone);
        message.warning('该手机号尚未注册，正在跳转到注册页面');
        navigate(buildRegisterUrl({ phone: normalizedPhone }));
      }
    } finally {
      setSubmitting(false);
    }
  };

  // 发送邮箱验证码
  const handleSendEmailCode = async () => {
    if (!flow) return;

    const email = emailForm.getFieldValue('email');
    if (!email) {
      setFieldError(emailForm, 'email', '请输入邮箱地址');
      return;
    }

    try {
      await sendKratosLoginCode(flow.id, email);

      setEmailCodeSent(true);
      message.success('验证码已发送');

      setEmailCountdown(60);
      const timer = setInterval(() => {
        setEmailCountdown((prev) => {
          if (prev <= 1) {
            clearInterval(timer);
            setEmailCodeSent(false);
            return 0;
          }
          return prev - 1;
        });
      }, 1000);
    } catch (error: any) {
      console.error('发送验证码失败:', error);
      const result = handleApiError(emailForm, error, 'email');

      if (result.isAccountNotFound) {
        message.warning('该邮箱尚未注册，正在跳转到注册页面');
        setTimeout(() => {
          navigate(buildRegisterUrl({ email }));
        }, 1500);
      }
    }
  };

  // 邮箱验证码登录提交
  const handleEmailLogin = async (values: { email: string; emailCode: string }) => {
    if (!flow) return;

    try {
      setSubmitting(true);
      await submitLoginCode(flow.id, values.email, values.emailCode);

      message.success('登录成功');
      await handleLoginSuccess();
    } catch (error: any) {
      console.error('登录失败:', error);
      if (handleBrowserRedirect(error)) return;
      if (error.response?.data?.error?.id === 'session_already_available') {
        message.info('您已登录，正在跳转...');
        await handleLoginSuccess();
        return;
      }
      const result = handleApiError(emailForm, error, 'emailCode');

      if (result.isAccountNotFound) {
        message.warning('该邮箱尚未注册，正在跳转到注册页面');
        navigate(buildRegisterUrl({ email: values.email }));
      }
    } finally {
      setSubmitting(false);
    }
  };

  // TOTP 验证码提交
  const handleTOTPSubmit = async () => {
    if (!flow || totpCode.length !== 6) return;

    try {
      setTotpSubmitting(true);
      await submitLoginTOTP(flow.id, totpCode);
      message.success('验证成功');
      await handleLoginSuccess();
    } catch (error: any) {
      console.error('TOTP 验证失败:', error);
      if (handleBrowserRedirect(error)) return;
      const errors = extractErrors(error.response?.data);
      const errorText = errors[0]?.text || '验证码错误，请重试';
      message.error(friendlyErrorMessage(errorText));
      setTotpCode('');
    } finally {
      setTotpSubmitting(false);
    }
  };

  // 动态生成 Tab 项 - 注意：需要包含 flow 作为依赖，确保 handler 闭包能访问最新的 flow
  const tabItems = useMemo(() => {
    const items = [];

    if (methods.includes('password')) {
      items.push({
        key: 'password',
        label: '密码登录',
        children: (
          <Form
            form={passwordForm}
            onFinish={handlePasswordLogin}
            layout="vertical"
            requiredMark={false}
          >
            <Form.Item
              name="identifier"
              rules={[{ required: true, message: '请输入账号' }]}
            >
              <Input
                placeholder="邮箱地址或手机号"
                size="large"
              />
            </Form.Item>
            <Form.Item
              name="password"
              rules={[{ required: true, message: '请输入密码' }]}
            >
              <Input.Password
                placeholder="密码"
                size="large"
              />
            </Form.Item>
            <Form.Item>
              <Button
                type="primary"
                htmlType="submit"
                block
                size="large"
                loading={submitting}
              >
                登 录
              </Button>
            </Form.Item>
          </Form>
        ),
      });
    }

    if (methods.includes('phone')) {
      items.push({
        key: 'phone',
        label: '手机验证码',
        children: (
          <Form
            form={phoneForm}
            onFinish={handleSMSLogin}
            layout="vertical"
            requiredMark={false}
          >
            <Form.Item
              name="phone"
              rules={[{ required: true, message: '请输入手机号' }]}
            >
              <Input
                placeholder="手机号码"
                size="large"
              />
            </Form.Item>
            <Form.Item
              name="smsCode"
              rules={[{ required: true, message: '请输入验证码' }]}
            >
              <div className="flex gap-2">
                <Input
                  placeholder="验证码"
                  size="large"
                  className="flex-1"
                  onChange={(e) => phoneForm.setFieldValue('smsCode', e.target.value)}
                />
                <Button
                  size="large"
                  onClick={handleSendSMSCode}
                  disabled={smsCodeSent}
                >
                  {smsCodeSent ? `${smsCountdown}s` : '发送验证码'}
                </Button>
              </div>
            </Form.Item>
            <Form.Item>
              <Button
                type="primary"
                htmlType="submit"
                block
                size="large"
                loading={submitting}
              >
                登 录
              </Button>
            </Form.Item>
          </Form>
        ),
      });
    }

    if (methods.includes('email')) {
      items.push({
        key: 'email',
        label: '邮箱验证码',
        children: (
          <Form
            form={emailForm}
            onFinish={handleEmailLogin}
            layout="vertical"
            requiredMark={false}
          >
            <Form.Item
              name="email"
              rules={[
                { required: true, message: '请输入邮箱' },
                { type: 'email', message: '请输入有效的邮箱地址' }
              ]}
            >
              <Input
                placeholder="邮箱地址"
                size="large"
              />
            </Form.Item>
            <Form.Item
              name="emailCode"
              rules={[{ required: true, message: '请输入验证码' }]}
            >
              <div className="flex gap-2">
                <Input
                  placeholder="验证码"
                  size="large"
                  className="flex-1"
                  onChange={(e) => emailForm.setFieldValue('emailCode', e.target.value)}
                />
                <Button
                  size="large"
                  onClick={handleSendEmailCode}
                  disabled={emailCodeSent}
                >
                  {emailCodeSent ? `${emailCountdown}s` : '发送验证码'}
                </Button>
              </div>
            </Form.Item>
            <Form.Item>
              <Button
                type="primary"
                htmlType="submit"
                block
                size="large"
                loading={submitting}
              >
                登 录
              </Button>
            </Form.Item>
          </Form>
        ),
      });
    }

    return items;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [
    methods.join(','),
    smsCodeSent,
    smsCountdown,
    emailCodeSent,
    emailCountdown,
    submitting,
    flow, // 关键：添加 flow 作为依赖，确保 handler 能访问最新的 flow
  ]);

  // OAuth2 流程：检查 session 状态
  if (loginChallenge && (!sessionCheckComplete || hasExistingSession)) {
    return <ThemedLoading message="检查登录状态..." />;
  }

  if (loading) {
    return <ThemedLoading message="加载中..." />;
  }

  // TOTP 二次认证界面
  if (isTOTPRequired) {
    return (
      <div className="login-form">
        <div className="text-center mb-4">
          <h3 style={{ fontSize: 18, fontWeight: 600, marginBottom: 8 }}>双因素认证</h3>
          <p style={{ color: '#666' }}>请输入身份验证器应用中的 6 位验证码</p>
        </div>
        <Input
          size="large"
          placeholder="000000"
          maxLength={6}
          value={totpCode}
          onChange={(e) => setTotpCode(e.target.value.replace(/\D/g, ''))}
          onPressEnter={handleTOTPSubmit}
          style={{ textAlign: 'center', fontSize: 24, letterSpacing: 8, fontFamily: 'monospace' }}
          autoFocus
        />
        <Button
          type="primary"
          block
          size="large"
          loading={totpSubmitting}
          disabled={totpCode.length !== 6}
          onClick={handleTOTPSubmit}
          style={{ marginTop: 16 }}
        >
          验 证
        </Button>
      </div>
    );
  }

  return (
    <div className="login-form">
      {/* 动态渲染登录方式 */}
      {tabItems.length > 1 ? (
        <Tabs
          activeKey={activeTab}
          onChange={(key) => setActiveTab(key as any)}
          items={tabItems}
        />
      ) : (
        <div>{tabItems[0]?.children}</div>
      )}

      {/* 社交登录 */}
      {enableSocial && flow?.ui?.nodes?.some((n: any) => n.group === 'oidc') && (
        <>
          <Divider>或</Divider>
          <div className="mt-6">
            <SocialLogin flow={flow} />
          </div>
        </>
      )}
    </div>
  );
};
