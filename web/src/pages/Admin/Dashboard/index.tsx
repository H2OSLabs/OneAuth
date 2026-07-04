import { useEffect, useState } from 'react';
import { Card, Col, Row, Statistic, Spin, Typography } from 'antd';
import {
  UserOutlined,
  AppstoreOutlined,
  LockOutlined,
  SafetyCertificateOutlined,
} from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import {
  getAdminStats,
  listLockedAccounts,
  listScopes,
  listRoles,
  type AdminStats,
} from '../../../services/admin';

const { Text } = Typography;

export default function DashboardPage() {
  const navigate = useNavigate();
  const { t } = useTranslation();
  const [stats, setStats] = useState<AdminStats | null>(null);
  const [lockedCount, setLockedCount] = useState(0);
  const [scopeCount, setScopeCount] = useState(0);
  const [roleCount, setRoleCount] = useState(0);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    Promise.allSettled([
      getAdminStats().then(setStats),
      listLockedAccounts().then((l) => setLockedCount(l?.length || 0)),
      listScopes().then((s) => setScopeCount(s?.length || 0)),
      listRoles().then((r) => setRoleCount(r?.length || 0)),
    ]).finally(() => setLoading(false));
  }, []);

  if (loading) return <Spin size="large" />;

  return (
    <div>
      <Text strong style={{ fontSize: 20, display: 'block', marginBottom: 24 }}>{t('dashboard.title')}</Text>
      <Row gutter={[16, 16]}>
        <Col xs={12} sm={8} lg={6}>
          <Card hoverable onClick={() => navigate('/admin/users')}>
            <Statistic
              title={t('dashboard.totalUsers')}
              value={stats?.total_users ?? '-'}
              prefix={<UserOutlined />}
              suffix={stats && !stats.total_users_exact ? '+' : undefined}
            />
          </Card>
        </Col>
        <Col xs={12} sm={8} lg={6}>
          <Card hoverable onClick={() => navigate('/admin/clients')}>
            <Statistic
              title={t('dashboard.oauthClients')}
              value={stats?.total_clients ?? '-'}
              prefix={<AppstoreOutlined />}
            />
          </Card>
        </Col>
        <Col xs={12} sm={8} lg={6}>
          <Card hoverable onClick={() => navigate('/admin/lockout')}>
            <Statistic
              title={t('dashboard.lockedAccounts')}
              value={lockedCount}
              prefix={<LockOutlined />}
              valueStyle={lockedCount > 0 ? { color: '#cf1322' } : undefined}
            />
          </Card>
        </Col>
        <Col xs={12} sm={8} lg={6}>
          <Card hoverable onClick={() => navigate('/admin/scopes')}>
            <Statistic
              title={t('dashboard.oauthScopes')}
              value={scopeCount}
              prefix={<SafetyCertificateOutlined />}
            />
          </Card>
        </Col>
        <Col xs={12} sm={8} lg={6}>
          <Card hoverable onClick={() => navigate('/admin/roles')}>
            <Statistic
              title={t('dashboard.rolesDefined')}
              value={roleCount}
              prefix={<UserOutlined />}
            />
          </Card>
        </Col>
      </Row>
    </div>
  );
}
