import React, { useState, useEffect } from 'react';
import { Form, Input, Button, message } from 'antd';
import { updateProfileTraits, extractErrors, friendlyErrorMessage, getGeneralError } from '../../services/kratos';
import type { SettingsFlow } from '@ory/kratos-client';
import { useAuth } from '../../hooks/useAuth';

interface Props {
  flow: SettingsFlow;
  onSuccess: () => void;
}

export const ProfileEditForm: React.FC<Props> = ({ flow, onSuccess }) => {
  const { identity, refetch } = useAuth();
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);

  /**
   * 设置表单字段错误
   */
  const setFieldError = (fieldName: string, error: string) => {
    form.setFields([{ name: fieldName, errors: [friendlyErrorMessage(error)] }]);
  };

  useEffect(() => {
    if (identity?.traits) {
      form.setFieldsValue({
        username: identity.traits.username || '',
        display_name: identity.traits.display_name || '',
        firstName: identity.traits.name?.first || '',
        lastName: identity.traits.name?.last || '',
      });
    }
  }, [identity, form]);

  const handleSubmit = async (values: any) => {
    try {
      setLoading(true);

      // 保留现有的 email 和 phone（必须字段）
      // 注意：根据 identity schema 的 oneOf 约束，email 或 phone 至少要有一个
      const traits: any = {};

      // 保留已有的 email 和 phone
      if (identity?.traits.email) {
        traits.email = identity.traits.email;
      }
      if (identity?.traits.phone) {
        traits.phone = identity.traits.phone;
      }

      if (values.username) {
        traits.username = values.username;
      }

      if (values.display_name) {
        traits.display_name = values.display_name;
      }

      if (values.firstName || values.lastName) {
        traits.name = {
          first: values.firstName || '',
          last: values.lastName || '',
        };
      }

      await updateProfileTraits(flow.id, traits);

      message.success('个人信息修改成功');
      await refetch();
      onSuccess();
    } catch (error: any) {
      console.error('修改个人信息失败:', error);
      const responseData = error.response?.data;
      const errors = extractErrors(responseData);
      const generalError = getGeneralError(responseData);
      const msg = generalError || errors[0]?.text || '修改失败，请重试';
      // 设置到 username 字段（最常见的错误来源）
      setFieldError('username', msg);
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
          label="用户名 (可选)"
          name="username"
          rules={[
            { min: 3, max: 30, message: '用户名长度3-30位' },
            { pattern: /^[a-zA-Z0-9._-]+$/, message: '只能包含字母、数字、点、下划线、连字符' },
          ]}
          tooltip="用于登录，如果填写则可以用用户名登录"
        >
          <Input size="large" placeholder="username（可选，如 john.doe）" />
        </Form.Item>

        <Form.Item
          label="显示名称 (可选)"
          name="display_name"
          rules={[
            { min: 1, max: 50, message: '显示名称长度1-50字符' },
          ]}
          tooltip="用于展示的昵称，可以使用中文、Emoji等"
        >
          <Input size="large" placeholder="显示名称（可选，支持中文、Emoji）" />
        </Form.Item>

        <Form.Item label="姓名">
          <div className="flex gap-2">
            <Form.Item name="lastName" noStyle>
              <Input placeholder="姓" size="large" className="flex-1" />
            </Form.Item>
            <Form.Item name="firstName" noStyle>
              <Input placeholder="名" size="large" className="flex-1" />
            </Form.Item>
          </div>
        </Form.Item>

        <Form.Item>
          <Button type="primary" htmlType="submit" block size="large" loading={loading}>
            保存修改
          </Button>
        </Form.Item>
      </Form>
    </div>
  );
};
