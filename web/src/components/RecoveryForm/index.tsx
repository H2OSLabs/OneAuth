import React, { useState, useEffect, useCallback } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { Button, Input, Form, message, Alert, Tabs } from 'antd';
import {
  initRecoveryFlow,
  submitRecovery,
  submitRecoveryCode,
  extractErrors,
  sendPhoneRecoveryCode,
  verifyPhoneRecoveryCode,
  friendlyErrorMessage,
  getGeneralError
} from '../../services/kratos';
import { ThemedLoading } from '../ThemedLoading';
import { createNavigatePathBuilder } from '../../utils/navigation';
import { validatePhone } from '../../utils/validation';

export const RecoveryForm: React.FC = () => {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();

  // 构建保留必要参数的导航路径
  const buildNavigatePath = useCallback(
    (basePath: string, extraParams: Record<string, string> = {}) =>
      createNavigatePathBuilder(searchParams)(basePath, extraParams),
    [searchParams]
  );
  const [form] = Form.useForm();

  // 流程步骤: 0=发送验证码, 1=验证码验证, 2=设置新密码
  const [currentStep, setCurrentStep] = useState(0);

  // Recovery Method: 'email' | 'phone'
  const [method, setMethod] = useState<'email' | 'phone'>('email');

  // Flow 状态
  const [flowId, setFlowId] = useState<string>('');
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);

  // 验证码状态
  const [codeSent, setCodeSent] = useState(false);
  const [countdown, setCountdown] = useState(0);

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

  // 初始化找回流程
  useEffect(() => {
    const init = async () => {
      try {
        const flow = await initRecoveryFlow();
        setFlowId(flow.id);
      } catch (error: any) {
        console.error('初始化找回流程失败:', error);
        message.error('初始化失败，请刷新页面重试');
      } finally {
        setLoading(false);
      }
    };
    init();
  }, []);

  // 发送验证码
  const handleSendCode = async () => {
    try {
      // 验证字段
      const field = method === 'email' ? 'email' : 'phone';
      await form.validateFields([field]);

      const identifier = form.getFieldValue(field);

      if (!identifier) {
        message.warning(`请先输入${method === 'email' ? '邮箱' : '手机号'}`);
        return;
      }

      if (method === 'email') {
        // 邮箱恢复：使用 Kratos recovery flow
        await submitRecovery(flowId, identifier);
      } else {
        // 手机号恢复：使用安全的密码恢复 API
        // 注意：Kratos v25.4.0 的 recovery code 方法不支持手机号
        // 使用 OneAuth 后端的安全封装 API
        await sendPhoneRecoveryCode(identifier);
      }

      message.success(`验证码已发送到${method === 'email' ? '邮箱' : '手机'}`);
      setCodeSent(true);
      setCurrentStep(1);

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
      const primaryField = method === 'email' ? 'email' : 'phone';
      handleApiError(error, primaryField);
    }
  };

  // 验证验证码
  const handleSubmit = async (values: any) => {
    try {
      setSubmitting(true);

      const identifier = values.email || values.phone;
      console.log('🔄 [RecoveryForm] 提交验证码:', { method, identifier, code: values.code });

      if (method === 'email') {
        // 邮箱恢复：使用 Kratos recovery flow
        if (!flowId) {
          message.error('找回流程未初始化，请刷新页面重试');
          return;
        }

        const response = await submitRecoveryCode(flowId, identifier, values.code);
        console.log('📥 [RecoveryForm] Recovery 验证成功响应:', response);

        // Kratos v25.4.0: 验证成功后会重定向到 settings flow
        // 检查响应中的 continue_with 或 redirect_browser_to
        if ((response as any)?.continue_with) {
          const continueWith = (response as any).continue_with;
          console.log('📥 [RecoveryForm] continue_with:', continueWith);

          const settingsAction = continueWith.find((item: any) =>
            item.action === 'show_settings_ui'
          );

          if (settingsAction?.flow?.id) {
            message.success('验证成功，请设置新密码');
            navigate(buildNavigatePath('/settings', { flow: settingsAction.flow.id, recovery: 'true' }));
            return;
          }
        }

        // 检查 redirect_browser_to（浏览器流程）
        const redirectUrl = (response as any)?.redirect_browser_to;
        if (redirectUrl) {
          console.log('📥 [RecoveryForm] redirect_browser_to:', redirectUrl);
          const url = new URL(redirectUrl, window.location.origin);
          const settingsFlowId = url.searchParams.get('flow');

          if (settingsFlowId) {
            message.success('验证成功，请设置新密码');
            navigate(buildNavigatePath('/settings', { flow: settingsFlowId, recovery: 'true' }));
            return;
          }
        }

        // 如果没有明确的重定向，说明可能需要刷新 flow 或手动跳转到 settings
        message.success('验证成功，正在跳转...');
        setTimeout(() => {
          navigate(buildNavigatePath('/settings', { recovery: 'true' }));
        }, 1000);

      } else {
        // 手机号恢复：使用安全的密码恢复 API
        // 新的 API 需要同时提供验证码和新密码
        if (!values.new_password) {
          message.error('请输入新密码');
          return;
        }

        const result = await verifyPhoneRecoveryCode(identifier, values.code, values.new_password);
        console.log('📥 [RecoveryForm] 手机号密码恢复成功:', result);

        // 密码已重置成功，直接跳转到登录页
        message.success('密码重置成功，请使用新密码登录');
        setTimeout(() => {
          navigate(buildNavigatePath('/login'));
        }, 1000);
      }

    } catch (error: any) {
      console.error('❌ [RecoveryForm] 验证失败:', error);

      // 处理邮箱恢复的 422 重定向响应
      if (method === 'email' && error.response?.status === 422) {
        const redirectUrl = error.response?.data?.redirect_browser_to;
        if (redirectUrl) {
          console.log('📥 [RecoveryForm] 422 redirect_browser_to:', redirectUrl);
          const url = new URL(redirectUrl, window.location.origin);
          const settingsFlowId = url.searchParams.get('flow');

          if (settingsFlowId) {
            message.success('验证成功，请设置新密码');
            navigate(buildNavigatePath('/settings', { flow: settingsFlowId, recovery: 'true' }));
            return;
          }
        }
      }

      // 设置到验证码字段
      handleApiError(error, 'code');
    } finally {
      setSubmitting(false);
    }
  };

  // 重新发送验证码
  const handleResendCode = async () => {
    try {
      const identifier = form.getFieldValue(method === 'email' ? 'email' : 'phone');

      if (method === 'email') {
        await submitRecovery(flowId, identifier);
      } else {
        await sendPhoneRecoveryCode(identifier);
      }

      message.success('验证码已重新发送');
      setCodeSent(true);

      // 重新倒计时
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
      message.error('重新发送失败，请稍后重试');
    }
  };

  if (loading) {
    return <ThemedLoading message="加载中..." />;
  }

  // Toggle method
  const handleMethodChange = (key: string) => {
    setMethod(key as 'email' | 'phone');
    form.resetFields();
  };

  return (
    <div className="recovery-form">
      {/* 步骤 0: 选择找回方式并输入标识符 */}
      {currentStep === 0 && (
        <>
          <Tabs
            activeKey={method}
            onChange={handleMethodChange}
            centered
            className="mb-4"
            items={[
              { label: '邮箱找回', key: 'email' },
              { label: '手机号找回', key: 'phone' },
            ]}
          />

          <Form
            form={form}
            layout="vertical"
            autoComplete="off"
            initialValues={{ method: 'email' }}
          >
            {/* 提示信息 */}
            {method === 'email' ? (
              <Alert
                message="通过邮箱找回"
                description="验证码将发送到您的注册邮箱。"
                type="info"
                showIcon
                className="mb-4"
              />
            ) : (
              <Alert
                message="通过手机号找回"
                description="验证码将以短信形式发送到您的手机。"
                type="info"
                showIcon
                className="mb-4"
              />
            )}

            {method === 'email' && (
              <Form.Item
                label="邮箱地址"
                name="email"
                rules={[
                  { required: true, message: '请输入邮箱' },
                  { type: 'email', message: '邮箱格式不正确' },
                ]}
              >
                <Input size="large" placeholder="your@email.com" />
              </Form.Item>
            )}

            {method === 'phone' && (
              <Form.Item
                label="手机号"
                name="phone"
                rules={[
                  { required: true, message: '请输入手机号' },
                  {
                    validator: (_, value) =>
                      !value || validatePhone(value) ? Promise.resolve() : Promise.reject('请输入有效的手机号'),
                  },
                ]}
              >
                <Input size="large" placeholder="13800138000" />
              </Form.Item>
            )}

            {/* 发送验证码按钮 */}
            <Button
              type="primary"
              block
              size="large"
              onClick={handleSendCode}
              loading={loading} // Usually handleSendCode isn't tied to overall loading but a local submitting state if we separate it. But here we reused logic. Actually let's restrict click if sending.
            >
              发送验证码
            </Button>
          </Form>
        </>
      )}

      {/* 步骤 1: 输入验证码 */}
      {currentStep === 1 && (
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
          autoComplete="off"
        >
          {/* 显示发送到的目标 */}
          <Alert
            message="验证码已发送"
            description={`验证码已发送到您的${method === 'email' ? '邮箱' : '手机'}，请查收`}
            type="success"
            showIcon
            className="mb-4"
          />

          {/* Hidden fields for identifier persistence across steps safely */}
          <Form.Item name="email" hidden><Input /></Form.Item>
          <Form.Item name="phone" hidden><Input /></Form.Item>

          {/* 验证码输入 */}
          <Form.Item
            label="验证码"
            name="code"
            rules={[{ required: true, message: '请输入验证码' }]}
          >
            <Input size="large" placeholder="请输入验证码" />
          </Form.Item>

          {/* 手机号恢复：直接输入新密码 */}
          {method === 'phone' && (
            <>
              <Form.Item
                label="新密码"
                name="new_password"
                rules={[
                  { required: true, message: '请输入新密码' },
                  { min: 8, message: '密码至少8个字符' }
                ]}
              >
                <Input.Password size="large" placeholder="请输入新密码（至少8个字符）" />
              </Form.Item>
              <Form.Item
                label="确认密码"
                name="confirm_password"
                dependencies={['new_password']}
                rules={[
                  { required: true, message: '请确认密码' },
                  ({ getFieldValue }) => ({
                    validator(_, value) {
                      if (!value || getFieldValue('new_password') === value) {
                        return Promise.resolve();
                      }
                      return Promise.reject(new Error('两次输入的密码不一致'));
                    },
                  }),
                ]}
              >
                <Input.Password size="large" placeholder="请再次输入新密码" />
              </Form.Item>
            </>
          )}

          {/* 重新发送验证码 */}
          <div className="mb-4 text-center">
            {codeSent ? (
              <span className="text-gray-500">{countdown}s 后可重新发送</span>
            ) : (
              <a onClick={handleResendCode} className="text-blue-500 cursor-pointer">
                重新发送验证码
              </a>
            )}
          </div>

          {/* 提交按钮 */}
          <Button
            type="primary"
            htmlType="submit"
            block
            size="large"
            loading={submitting}
          >
            {method === 'phone' ? '验证并重置密码' : '验证并继续'}
          </Button>
        </Form>
      )}
    </div>
  );
};
