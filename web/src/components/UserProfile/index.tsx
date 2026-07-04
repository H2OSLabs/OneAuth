import React, { useCallback } from 'react';
import { Card, Descriptions, Avatar, Button, Spin, Alert, Badge, Tag } from 'antd';
import { UserOutlined, SafetyOutlined, ClockCircleOutlined } from '@ant-design/icons';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { useAuth } from '../../hooks/useAuth';

export const UserProfile: React.FC = () => {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();

  // 构建保留 client_id 的导航路径
  const buildSettingsPath = useCallback((tab: string) => {
    const params = new URLSearchParams();
    params.set('tab', tab);
    const clientId = searchParams.get('client_id');
    if (clientId) params.set('client_id', clientId);
    return `/settings?${params.toString()}`;
  }, [searchParams]);
  const { identity, session, loading, logout, authMethods, aal } = useAuth();

  if (loading) {
    return (
      <div className="flex justify-center items-center h-64">
        <Spin size="large" />
      </div>
    );
  }

  if (!identity) {
    return <Alert message="未找到用户信息" type="warning" showIcon />;
  }

  const { traits } = identity;
  const displayName = traits.name
    ? `${traits.name.last}${traits.name.first}`
    : traits.username || traits.email;

  // 格式化日期时间
  const formatDateTime = (dateStr?: string) => {
    if (!dateStr) return '-';
    return new Date(dateStr).toLocaleString('zh-CN');
  };

  // 认证方法翻译
  const getAuthMethodName = (method?: string) => {
    if (!method) return '未知';
    const methodMap: Record<string, string> = {
      password: '密码认证',
      code: '验证码',
      oidc: '社交登录',
      totp: '双因素认证',
    };
    return methodMap[method] || method;
  };

  // AAL 等级说明
  const getAALBadge = (level: string) => {
    if (level === 'aal2') {
      return <Badge status="success" text="双因素认证" />;
    }
    return <Badge status="processing" text="单因素认证" />;
  };

  return (
    <div className="max-w-4xl mx-auto p-6">
      <Card>
        <div className="flex flex-col items-center mb-6">
          <Avatar size={80} icon={<UserOutlined />} src={traits.avatar} />
          <h2 className="text-2xl font-bold mt-4">{displayName}</h2>
          <div className="mt-2">
            {session?.active ? (
              <Tag color="success">会话有效</Tag>
            ) : (
              <Tag color="error">会话失效</Tag>
            )}
            {getAALBadge(aal)}
          </div>
        </div>

        <Descriptions bordered column={1} title="基本信息">
          {traits.username && (
            <Descriptions.Item label="用户名">
              {traits.username}
            </Descriptions.Item>
          )}

          {traits.email && (
            <Descriptions.Item label="邮箱">
              {traits.email}
            </Descriptions.Item>
          )}

          {traits.phone && (
            <Descriptions.Item label="手机号">
              {traits.phone}
            </Descriptions.Item>
          )}

          <Descriptions.Item label="用户ID">
            <code className="text-xs">{identity.id}</code>
          </Descriptions.Item>
        </Descriptions>

        {session && (
          <Descriptions bordered column={1} title="会话信息" className="mt-6">
            <Descriptions.Item label="会话ID">
              <code className="text-xs">{session.id}</code>
            </Descriptions.Item>

            <Descriptions.Item label={<span><ClockCircleOutlined /> 认证时间</span>}>
              {formatDateTime(session.authenticated_at)}
            </Descriptions.Item>

            {session.issued_at && (
              <Descriptions.Item label="会话创建时间">
                {formatDateTime(session.issued_at)}
              </Descriptions.Item>
            )}

            <Descriptions.Item label="会话过期时间">
              {formatDateTime(session.expires_at)}
            </Descriptions.Item>

            <Descriptions.Item label={<span><SafetyOutlined /> 认证保证级别</span>}>
              {aal === 'aal2' ? (
                <span>
                  <Tag color="success">AAL2</Tag>
                  <span className="text-gray-500 text-sm">已启用双因素认证</span>
                </span>
              ) : (
                <span>
                  <Tag color="default">AAL1</Tag>
                  <span className="text-gray-500 text-sm">单因素认证</span>
                </span>
              )}
            </Descriptions.Item>

            {authMethods.length > 0 && (
              <Descriptions.Item label="认证方法">
                <div className="space-y-1">
                  {authMethods.map((method, index) => (
                    <div key={index}>
                      <Tag color="blue">{getAuthMethodName(method.method)}</Tag>
                      {method.completed_at && (
                        <span className="text-gray-500 text-xs ml-2">
                          {formatDateTime(method.completed_at)}
                        </span>
                      )}
                    </div>
                  ))}
                </div>
              </Descriptions.Item>
            )}
          </Descriptions>
        )}

        <div className="mt-6 space-y-2">
          <h3 className="text-lg font-semibold mb-3">账号管理</h3>
          <Button block onClick={() => navigate(buildSettingsPath('profile'))}>
            编辑个人信息
          </Button>
          <Button block onClick={() => navigate(buildSettingsPath('password'))}>
            修改密码
          </Button>
          <Button block onClick={() => navigate(buildSettingsPath('phone'))}>
            绑定/更换手机号
          </Button>
          <Button block onClick={() => navigate(buildSettingsPath('email'))}>
            绑定/更换邮箱
          </Button>
          <Button block onClick={() => navigate(buildSettingsPath('security'))}>
            双因素认证 (TOTP)
          </Button>
          <Button block danger onClick={logout}>
            登出
          </Button>
        </div>
      </Card>

      <Card className="mt-6" title="💡 关于 Kratos 认证机制">
        <div className="text-gray-700 space-y-3">
          <p>
            <strong>Session Cookie 认证：</strong>
            本系统使用 Ory Kratos 的 Session Cookie 机制，无需手动管理 JWT Token。
            Cookie 会自动随请求发送，确保安全性。
          </p>
          <p>
            <strong>认证保证级别 (AAL)：</strong>
            AAL1 表示单因素认证（密码或验证码），AAL2 表示双因素认证（需要额外的 TOTP 或 WebAuthn）。
          </p>
          <p>
            <strong>集成方式：</strong>
            其他应用可通过共享 Cookie 域名或调用 Kratos Admin API 验证会话。
            如需标准 OAuth2/OIDC Provider 功能，可配合 Ory Hydra 使用。
          </p>
        </div>
      </Card>
    </div>
  );
};
