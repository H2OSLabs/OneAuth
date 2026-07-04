import React, { useState } from 'react';
import { Form, Input, Button, message } from 'antd';
import { changePassword, extractErrors, friendlyErrorMessage, getGeneralError } from '../../services/kratos';
import type { SettingsFlow } from '@ory/kratos-client';

interface Props {
  flow: SettingsFlow;
  onSuccess: () => void;
}

export const PasswordChangeForm: React.FC<Props> = ({ flow, onSuccess }) => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);

  /**
   * 设置表单字段错误
   */
  const setFieldError = (fieldName: string, error: string) => {
    form.setFields([{ name: fieldName, errors: [friendlyErrorMessage(error)] }]);
  };

  const handleSubmit = async (values: any) => {
    try {
      setLoading(true);

      await changePassword(flow.id, values.password);

      message.success('密码修改成功');
      form.resetFields();
      onSuccess();
    } catch (error: any) {
      console.error('修改密码失败:', error);
      const responseData = error.response?.data;
      const errors = extractErrors(responseData);
      const generalError = getGeneralError(responseData);
      const msg = generalError || errors[0]?.text || '修改密码失败，请重试';
      setFieldError('password', msg);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <Form
        form={form}
        layout="vertical"
        onFinish={handleSubmit}
        autoComplete="off"
      >
        <Form.Item
          label="新密码"
          name="password"
          rules={[
            { required: true, message: '请输入新密码' },
            { min: 8, message: '密码至少8位' },
          ]}
        >
          <Input.Password size="large" placeholder="请输入新密码（至少8位）" />
        </Form.Item>

        <Form.Item
          label="确认密码"
          name="confirmPassword"
          dependencies={['password']}
          rules={[
            { required: true, message: '请确认密码' },
            ({ getFieldValue }) => ({
              validator(_, value) {
                if (!value || getFieldValue('password') === value) {
                  return Promise.resolve();
                }
                return Promise.reject(new Error('两次输入的密码不一致'));
              },
            }),
          ]}
        >
          <Input.Password size="large" placeholder="请再次输入新密码" />
        </Form.Item>

        <Form.Item>
          <Button type="primary" htmlType="submit" block size="large" loading={loading}>
            修改密码
          </Button>
        </Form.Item>
      </Form>
    </div>
  );
};
