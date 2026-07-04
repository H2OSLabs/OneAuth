import { useState, useEffect, useCallback } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { Button, Input, message, Alert, Form } from 'antd';
import { kratosClient } from '../../services/kratos-sdk';
import { changePassword, friendlyErrorMessage, extractErrors, getGeneralError } from '../../services/kratos';
import { ThemedLoading } from '../ThemedLoading';
import { createNavigatePathBuilder } from '../../utils/navigation';

export const SettingsForm = () => {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const flowId = searchParams.get('flow');
  const [form] = Form.useForm();

  const [submitting, setSubmitting] = useState(false);
  const [flowData, setFlowData] = useState<any>(null);

  // 构建保留必要参数的导航路径
  const buildNavigatePath = useCallback(
    (basePath: string, extraParams: Record<string, string> = {}) =>
      createNavigatePathBuilder(searchParams)(basePath, extraParams),
    [searchParams]
  );

  /**
   * 设置表单字段错误
   */
  const setFieldError = (fieldName: string, error: string) => {
    form.setFields([{ name: fieldName, errors: [friendlyErrorMessage(error)] }]);
  };

  useEffect(() => {
    if (!flowId) {
      message.error('无效的设置流程');
      navigate(buildNavigatePath('/login'));
      return;
    }

    // 获取 settings flow 数据
    const fetchFlow = async () => {
      try {
        const response = await kratosClient.getSettingsFlow({ id: flowId });
        setFlowData(response.data);
      } catch (error: any) {
        message.error('获取设置流程失败');
        navigate(buildNavigatePath('/login'));
      }
    };

    fetchFlow();
  }, [flowId, navigate, buildNavigatePath]);

  const handleResetPassword = async (values: { newPassword: string; confirmPassword: string }) => {
    if (!flowId) {
      message.error('无效的设置流程');
      return;
    }

    try {
      setSubmitting(true);

      await changePassword(flowId, values.newPassword);

      message.success('密码重置成功，请使用新密码登录');
      navigate(buildNavigatePath('/login'));
    } catch (error: any) {
      const responseData = error.response?.data;
      const errors = extractErrors(responseData);
      const generalError = getGeneralError(responseData);
      const errorMsg = generalError || errors[0]?.text || '密码重置失败';
      setFieldError('newPassword', errorMsg);
    } finally {
      setSubmitting(false);
    }
  };

  if (!flowData) {
    return <ThemedLoading message="加载中..." />;
  }

  return (
    <div className="settings-form">
      <Alert
        message="账号验证成功"
        description="请设置您的新密码"
        type="success"
        className="mb-6"
      />

      <Form
        form={form}
        layout="vertical"
        onFinish={handleResetPassword}
        autoComplete="off"
      >
        <Form.Item
          name="newPassword"
          rules={[
            { required: true, message: '请输入新密码' },
            { min: 8, message: '密码至少8位' },
          ]}
        >
          <Input.Password
            placeholder="新密码（至少8位）"
            size="large"
          />
        </Form.Item>

        <Form.Item
          name="confirmPassword"
          dependencies={['newPassword']}
          rules={[
            { required: true, message: '请确认密码' },
            ({ getFieldValue }) => ({
              validator(_, value) {
                if (!value || getFieldValue('newPassword') === value) {
                  return Promise.resolve();
                }
                return Promise.reject(new Error('两次密码不一致'));
              },
            }),
          ]}
        >
          <Input.Password
            placeholder="确认新密码"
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
            重置密码
          </Button>
        </Form.Item>
      </Form>
    </div>
  );
};
