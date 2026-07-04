import { useEffect, useState, useCallback } from 'react';
import { useSearchParams } from 'react-router-dom';
import { Card, Spin, Alert, Button, Space } from 'antd';
import { LogoutOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useClientTheme } from '../../hooks/useClientTheme';
import { useServerUIConfig } from '../../hooks/useServerUIConfig';

interface LogoutInfo {
  subject: string;
  client_name: string;
  rp_initiated: boolean;
  skip: boolean;
}

export default function LogoutPage() {
  const { t } = useTranslation();
  const [searchParams] = useSearchParams();
  const logoutChallenge = searchParams.get('logout_challenge');
  const [error, setError] = useState<string | null>(null);
  const [logoutInfo, setLogoutInfo] = useState<LogoutInfo | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [loading, setLoading] = useState(true);

  useClientTheme();
  const { config } = useServerUIConfig();

  // 接受登出
  const acceptLogout = useCallback(async () => {
    if (!logoutChallenge) return;
    setSubmitting(true);
    try {
      const response = await fetch('/api/hydra/logout/accept', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ logout_challenge: logoutChallenge }),
      });
      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.error || t('logout.acceptFailed'));
      }
      const data = await response.json();
      window.location.href = data.redirect_to;
    } catch (err: any) {
      setError(err.message || t('logout.acceptFailed'));
      setSubmitting(false);
    }
  }, [logoutChallenge, t]);

  // 拒绝登出（直接回到首页）
  const cancelLogout = useCallback(() => {
    window.location.href = '/';
  }, []);

  // 加载 logout 信息
  useEffect(() => {
    async function fetchLogoutInfo() {
      if (!logoutChallenge) {
        setError(t('logout.missingChallenge'));
        setLoading(false);
        return;
      }

      try {
        const response = await fetch(
          `/api/hydra/logout/info?logout_challenge=${encodeURIComponent(logoutChallenge)}`,
          { credentials: 'include' }
        );
        if (!response.ok) {
          const errorData = await response.json();
          throw new Error(errorData.error || t('logout.fetchFailed'));
        }
        const info: LogoutInfo = await response.json();

        // 如果 skip=true（客户端配置了跳过登出确认），自动接受
        if (info.skip) {
          acceptLogout();
          return;
        }

        setLogoutInfo(info);
        setLoading(false);
      } catch (err: any) {
        setError(err.message || t('logout.fetchFailed'));
        setLoading(false);
      }
    }

    fetchLogoutInfo();
  }, [logoutChallenge, acceptLogout, t]);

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
            message={t('logout.error')}
            description={error}
            type="error"
            showIcon
            className="mb-4"
          />
        ) : loading || !logoutInfo ? (
          <div className="py-8 text-center">
            <Spin size="large" />
            <p className="mt-4 text-gray-600">{t('logout.loading')}</p>
          </div>
        ) : (
          <>
            <div className="text-center mb-6">
              <LogoutOutlined style={{ fontSize: 48, color: '#faad14' }} />
              <p className="text-gray-700 text-base mt-4">
                {t('logout.confirmMessage', { client: logoutInfo.client_name })}
              </p>
            </div>

            {/* Action buttons */}
            <Space direction="vertical" style={{ width: '100%' }} size={8}>
              <Button
                type="primary"
                danger
                block
                size="large"
                icon={<LogoutOutlined />}
                loading={submitting}
                onClick={acceptLogout}
              >
                {t('logout.confirm')}
              </Button>
              <Button
                block
                size="large"
                loading={submitting}
                onClick={cancelLogout}
              >
                {t('logout.cancel')}
              </Button>
            </Space>
          </>
        )}
      </Card>
    </div>
  );
}
