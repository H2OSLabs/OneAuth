import React, { useState } from 'react';
import { Form, Input, Button, message, Alert, Steps } from 'antd';
import { updateEmail, sendEmailVerification, verifyEmail, extractErrors, friendlyErrorMessage, getGeneralError } from '../../services/kratos';
import type { SettingsFlow } from '@ory/kratos-client';
import { useAuth } from '../../hooks/useAuth';

interface Props {
  flow: SettingsFlow;
  onSuccess: () => void;
}

export const EmailChangeForm: React.FC<Props> = ({ flow, onSuccess }) => {
  const { identity } = useAuth();
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);

  const [currentStep, setCurrentStep] = useState(0);
  const [newEmail, setNewEmail] = useState('');
  const [verificationFlowId, setVerificationFlowId] = useState('');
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

  const handleUpdateEmail = async (values: any) => {
    try {
      setLoading(true);

      // 步骤 1: 更新 traits.email
      await updateEmail(flow.id, values.email);
      setNewEmail(values.email);

      // 步骤 2: 发送验证码
      const verificationFlow = await sendEmailVerification(values.email);
      setVerificationFlowId(verificationFlow.id);

      message.success('验证码已发送到新邮箱');
      setCurrentStep(1);

      // 倒计时
      let count = 60;
      setCountdown(count);
      const timer = setInterval(() => {
        count--;
        setCountdown(count);
        if (count <= 0) {
          clearInterval(timer);
        }
      }, 1000);
    } catch (error: any) {
      console.error('修改邮箱失败:', error);
      handleApiError(error, 'email');
    } finally {
      setLoading(false);
    }
  };

  const handleVerifyCode = async (values: any) => {
    try {
      setLoading(true);

      await verifyEmail(verificationFlowId, values.code);

      message.success('邮箱修改并验证成功');
      onSuccess();

      // 重置表单
      form.resetFields();
      setCurrentStep(0);
    } catch (error: any) {
      console.error('验证码错误:', error);
      handleApiError(error, 'code');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <Alert
        message="当前邮箱"
        description={identity?.traits?.email || '未设置'}
        type="info"
        showIcon
        className="mb-4"
      />

      <Steps current={currentStep} className="mb-6">
        <Steps.Step title="输入新邮箱" />
        <Steps.Step title="验证新邮箱" />
      </Steps>

      {currentStep === 0 && (
        <Form
          form={form}
          layout="vertical"
          onFinish={handleUpdateEmail}
          autoComplete="off"
        >
          <Form.Item
            label="新邮箱地址"
            name="email"
            rules={[
              { required: true, message: '请输入新邮箱' },
              { type: 'email', message: '邮箱格式不正确' },
            ]}
          >
            <Input size="large" placeholder="your@email.com" />
          </Form.Item>

          <Form.Item>
            <Button type="primary" htmlType="submit" block size="large" loading={loading}>
              下一步
            </Button>
          </Form.Item>
        </Form>
      )}

      {currentStep === 1 && (
        <Form
          form={form}
          layout="vertical"
          onFinish={handleVerifyCode}
          autoComplete="off"
        >
          <Alert
            message={`验证码已发送到 ${newEmail}`}
            type="success"
            showIcon
            className="mb-4"
          />

          <Form.Item
            label="验证码"
            name="code"
            rules={[
              { required: true, message: '请输入验证码' },
            ]}
          >
            <Input size="large" placeholder="请输入6位验证码" />
          </Form.Item>

          <Form.Item>
            <div className="flex gap-2">
              <Button
                block
                size="large"
                onClick={() => setCurrentStep(0)}
              >
                上一步
              </Button>
              <Button
                type="primary"
                htmlType="submit"
                block
                size="large"
                loading={loading}
              >
                完成验证
              </Button>
            </div>
          </Form.Item>

          {countdown > 0 && (
            <div className="text-center text-gray-500">
              {countdown}秒后可重新发送
            </div>
          )}
        </Form>
      )}
    </div>
  );
};
