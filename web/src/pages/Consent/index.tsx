import { useEffect, useState, useCallback } from 'react';
import { useSearchParams } from 'react-router-dom';
import { Card, Spin, Alert, Button, Checkbox, Space, Divider } from 'antd';
import { LockOutlined, CheckCircleOutlined } from '@ant-design/icons';
import { useClientTheme } from '../../hooks/useClientTheme';
import { useServerUIConfig } from '../../hooks/useServerUIConfig';

interface ScopeDetail {
  name: string;
  description: string;
}

interface ConsentInfo {
  requested_scope: string[];
  scope_details: ScopeDetail[];
  client: {
    client_id: string;
    client_name: string;
    client_uri: string;
    logo_uri: string;
  };
  subject: string;
  skip: boolean;
}

export default function ConsentPage() {
  const [searchParams] = useSearchParams();
  const consentChallenge = searchParams.get('consent_challenge');
  const [error, setError] = useState<string | null>(null);
  const [consentInfo, setConsentInfo] = useState<ConsentInfo | null>(null);
  const [selectedScopes, setSelectedScopes] = useState<string[]>([]);
  const [submitting, setSubmitting] = useState(false);
  const [loading, setLoading] = useState(true);

  useClientTheme();
  const { config } = useServerUIConfig();

  // 接受授权
  const acceptConsent = useCallback(async (grantScope?: string[]) => {
    if (!consentChallenge) return;
    setSubmitting(true);
    try {
      const response = await fetch('/api/hydra/consent/accept', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          consent_challenge: consentChallenge,
          ...(grantScope ? { grant_scope: grantScope } : {}),
        }),
      });
      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.error || '授权失败');
      }
      const data = await response.json();
      window.location.href = data.redirect_to;
    } catch (err: any) {
      setError(err.message || '授权处理失败');
      setSubmitting(false);
    }
  }, [consentChallenge]);

  // 拒绝授权
  const rejectConsent = useCallback(async () => {
    if (!consentChallenge) return;
    setSubmitting(true);
    try {
      const response = await fetch('/api/hydra/consent/reject', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ consent_challenge: consentChallenge }),
      });
      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.error || '拒绝授权失败');
      }
      const data = await response.json();
      window.location.href = data.redirect_to;
    } catch (err: any) {
      setError(err.message || '拒绝授权处理失败');
      setSubmitting(false);
    }
  }, [consentChallenge]);

  // 加载 consent 信息
  useEffect(() => {
    async function fetchConsentInfo() {
      if (!consentChallenge) {
        setError('缺少授权参数');
        setLoading(false);
        return;
      }

      try {
        const response = await fetch(
          `/api/hydra/consent/info?consent_challenge=${encodeURIComponent(consentChallenge)}`,
          { credentials: 'include' }
        );
        if (!response.ok) {
          const errorData = await response.json();
          throw new Error(errorData.error || '获取授权信息失败');
        }
        const info: ConsentInfo = await response.json();

        // 如果 skip=true（用户之前已授权且选择了"记住"），自动接受
        if (info.skip) {
          acceptConsent();
          return;
        }

        setConsentInfo(info);
        setSelectedScopes(info.requested_scope); // 默认全选
        setLoading(false);
      } catch (err: any) {
        setError(err.message || '获取授权信息失败');
        setLoading(false);
      }
    }

    fetchConsentInfo();
  }, [consentChallenge, acceptConsent]);

  const handleScopeChange = (checkedValues: string[]) => {
    // openid 不可取消
    if (consentInfo?.requested_scope.includes('openid') && !checkedValues.includes('openid')) {
      checkedValues.push('openid');
    }
    setSelectedScopes(checkedValues);
  };

  const title = config?.ui?.title || 'OneAuth';
  const logoUrl = config?.ui?.logo_url;

  return (
    <div
      className="auth-layout min-h-screen flex items-center justify-center bg-gray-50 p-4"
      style={config?.ui?.background_image ? { backgroundImage: `url(${config.ui.background_image})`, backgroundSize: 'cover' } : {}}
    >
      <Card className="auth-card w-full max-w-md">
        {/* Header */}
        <div className="text-center mb-6">
          {logoUrl ? (
            <img src={logoUrl} alt={title} className="h-12 mx-auto mb-2" />
          ) : (
            <h1 className="auth-title text-3xl font-bold mb-2">{title}</h1>
          )}
        </div>

        {error ? (
          <Alert
            message="授权失败"
            description={error}
            type="error"
            showIcon
            className="mb-4"
          />
        ) : loading || !consentInfo ? (
          <div className="py-8 text-center">
            <Spin size="large" />
            <p className="mt-4 text-gray-600">正在加载授权信息...</p>
          </div>
        ) : (
          <>
            {/* Client info */}
            <div className="text-center mb-4">
              {consentInfo.client.logo_uri && (
                <img
                  src={consentInfo.client.logo_uri}
                  alt={consentInfo.client.client_name}
                  className="h-12 mx-auto mb-2"
                  style={{ maxWidth: 48, borderRadius: 8 }}
                />
              )}
              <p className="text-gray-700 text-base">
                <strong>{consentInfo.client.client_name}</strong>
                {' '}请求访问您的账号
              </p>
              {consentInfo.client.client_uri && (
                <p className="text-gray-400 text-xs mt-1">{consentInfo.client.client_uri}</p>
              )}
            </div>

            <Divider style={{ margin: '16px 0' }}>
              <Space size={4}>
                <LockOutlined />
                <span>权限范围</span>
              </Space>
            </Divider>

            {/* Scope checkboxes */}
            <Checkbox.Group
              value={selectedScopes}
              onChange={handleScopeChange as any}
              style={{ width: '100%' }}
            >
              <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                {consentInfo.scope_details.map((scope) => (
                  <Checkbox
                    key={scope.name}
                    value={scope.name}
                    disabled={scope.name === 'openid'}
                    style={{ marginLeft: 0 }}
                  >
                    <div>
                      <span style={{ fontWeight: 500 }}>{scope.name}</span>
                      <div style={{ fontSize: 12, color: '#888', marginTop: 2 }}>
                        {scope.description}
                      </div>
                    </div>
                  </Checkbox>
                ))}
              </div>
            </Checkbox.Group>

            <Divider style={{ margin: '16px 0' }} />

            {/* Action buttons */}
            <Space direction="vertical" style={{ width: '100%' }} size={8}>
              <Button
                type="primary"
                block
                size="large"
                icon={<CheckCircleOutlined />}
                loading={submitting}
                onClick={() => acceptConsent(selectedScopes)}
              >
                授权
              </Button>
              <Button
                block
                size="large"
                loading={submitting}
                onClick={rejectConsent}
              >
                拒绝
              </Button>
            </Space>
          </>
        )}
      </Card>
    </div>
  );
}
