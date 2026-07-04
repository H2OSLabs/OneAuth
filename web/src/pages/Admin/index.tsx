import { useEffect, useState } from 'react';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import { Layout, Menu, Spin, Result, Button, Typography, theme, Dropdown } from 'antd';
import {
  DashboardOutlined,
  UserOutlined,
  AppstoreOutlined,
  SafetyCertificateOutlined,
  AuditOutlined,
  LogoutOutlined,
  LockOutlined,
  TeamOutlined,
  ThunderboltOutlined,
  SettingOutlined,
  GlobalOutlined,
  LoginOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { getAdminMe, hasPermission, type AdminMe } from '../../services/admin';
import { setLanguage } from '../../i18n/config';

const { Sider, Content, Header } = Layout;
const { Text } = Typography;

export default function AdminLayout() {
  const navigate = useNavigate();
  const location = useLocation();
  const { token: themeToken } = theme.useToken();
  const { t, i18n } = useTranslation();

  const [admin, setAdmin] = useState<AdminMe | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    getAdminMe()
      .then((me) => {
        if (!me.is_admin) {
          setError('forbidden');
        } else {
          setAdmin(me);
        }
      })
      .catch((err) => {
        if (err?.response?.status === 401) {
          setError('unauthenticated');
        } else if (err?.response?.status === 403) {
          setError('forbidden');
        } else {
          setError('error');
        }
      })
      .finally(() => setLoading(false));
  }, []);

  if (loading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '100vh' }}>
        <Spin size="large" tip={t('common.loading')} />
      </div>
    );
  }

  if (error === 'unauthenticated') {
    return (
      <Result
        status="403"
        title={t('admin.loginRequired')}
        subTitle={t('admin.loginRequiredDesc')}
        extra={<Button type="primary" onClick={() => navigate('/login')}>{t('admin.goToLogin')}</Button>}
      />
    );
  }

  if (error === 'forbidden') {
    return (
      <Result
        status="403"
        title={t('admin.accessDenied')}
        subTitle={t('admin.accessDeniedDesc')}
        extra={<Button type="primary" onClick={() => navigate('/')}>{t('admin.backToHome')}</Button>}
      />
    );
  }

  if (error) {
    return (
      <Result
        status="error"
        title={t('admin.error')}
        subTitle={t('admin.errorDesc')}
        extra={<Button type="primary" onClick={() => window.location.reload()}>{t('common.retry')}</Button>}
      />
    );
  }

  const selectedKey = (() => {
    if (location.pathname.startsWith('/admin/users')) return 'users';
    if (location.pathname.startsWith('/admin/clients')) return 'clients';
    if (location.pathname.startsWith('/admin/scopes')) return 'scopes';
    if (location.pathname.startsWith('/admin/providers')) return 'providers';
    if (location.pathname.startsWith('/admin/audit-logs')) return 'audit-logs';
    if (location.pathname.startsWith('/admin/lockout')) return 'lockout';
    if (location.pathname.startsWith('/admin/roles')) return 'roles';
    if (location.pathname.startsWith('/admin/rate-limit')) return 'rate-limit';
    if (location.pathname.startsWith('/admin/system')) return 'system';
    return 'dashboard';
  })();

  const langMenu = {
    items: [
      { key: 'zh', label: '中文' },
      { key: 'en', label: 'English' },
    ],
    onClick: ({ key }: { key: string }) => setLanguage(key),
  };

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider width={220} theme="light" style={{ borderRight: `1px solid ${themeToken.colorBorderSecondary}` }}>
        <div style={{ padding: '20px 16px', borderBottom: `1px solid ${themeToken.colorBorderSecondary}` }}>
          <Text strong style={{ fontSize: 18 }}>{t('admin.title')}</Text>
        </div>
        <Menu
          mode="inline"
          selectedKeys={[selectedKey]}
          style={{ border: 'none' }}
          items={[
            {
              key: 'dashboard',
              icon: <DashboardOutlined />,
              label: t('admin.menu.dashboard'),
              onClick: () => navigate('/admin'),
            },
            hasPermission(admin, 'user:read') ? {
              key: 'users',
              icon: <UserOutlined />,
              label: t('admin.menu.users'),
              onClick: () => navigate('/admin/users'),
            } : null,
            hasPermission(admin, 'client:read') ? {
              key: 'clients',
              icon: <AppstoreOutlined />,
              label: t('admin.menu.clients'),
              onClick: () => navigate('/admin/clients'),
            } : null,
            hasPermission(admin, 'scope:read') ? {
              key: 'scopes',
              icon: <SafetyCertificateOutlined />,
              label: t('admin.menu.scopes'),
              onClick: () => navigate('/admin/scopes'),
            } : null,
            hasPermission(admin, 'client:read') ? {
              key: 'providers',
              icon: <LoginOutlined />,
              label: t('admin.menu.providers'),
              onClick: () => navigate('/admin/providers'),
            } : null,
            hasPermission(admin, 'lockout:read') ? {
              key: 'lockout',
              icon: <LockOutlined />,
              label: t('admin.menu.lockout'),
              onClick: () => navigate('/admin/lockout'),
            } : null,
            hasPermission(admin, 'role:read') ? {
              key: 'roles',
              icon: <TeamOutlined />,
              label: t('admin.menu.roles'),
              onClick: () => navigate('/admin/roles'),
            } : null,
            hasPermission(admin, 'config:read') ? {
              key: 'rate-limit',
              icon: <ThunderboltOutlined />,
              label: t('admin.menu.rateLimit'),
              onClick: () => navigate('/admin/rate-limit'),
            } : null,
            hasPermission(admin, 'audit:read') ? {
              key: 'audit-logs',
              icon: <AuditOutlined />,
              label: t('admin.menu.auditLogs'),
              onClick: () => navigate('/admin/audit-logs'),
            } : null,
            hasPermission(admin, 'config:read') ? {
              key: 'system',
              icon: <SettingOutlined />,
              label: t('admin.menu.system'),
              onClick: () => navigate('/admin/system'),
            } : null,
          ].filter(Boolean)}
        />
        <div style={{ position: 'absolute', bottom: 0, width: '100%', padding: '12px 16px', borderTop: `1px solid ${themeToken.colorBorderSecondary}` }}>
          <Text type="secondary" style={{ fontSize: 12 }}>
            {admin?.traits?.email as string || admin?.traits?.username as string || admin?.identity_id?.slice(0, 8)}
          </Text>
        </div>
      </Sider>
      <Layout>
        <Header style={{ background: themeToken.colorBgContainer, padding: '0 24px', display: 'flex', justifyContent: 'flex-end', alignItems: 'center', gap: 8, borderBottom: `1px solid ${themeToken.colorBorderSecondary}` }}>
          <Dropdown menu={langMenu}>
            <Button type="text" icon={<GlobalOutlined />}>
              {i18n.language === 'zh' ? '中文' : 'EN'}
            </Button>
          </Dropdown>
          <Button
            type="text"
            icon={<LogoutOutlined />}
            onClick={() => navigate('/')}
          >
            {t('admin.exitAdmin')}
          </Button>
        </Header>
        <Content style={{ margin: 24 }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
}
