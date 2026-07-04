import { useEffect, useState } from 'react';
import { Table, Tag, Typography, Spin, Button, Tooltip } from 'antd';
import { ReloadOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { ColumnsType } from 'antd/es/table';
import { listRoles, type RoleDefinition } from '../../../services/admin';

const { Text } = Typography;

const PERM_COLORS: Record<string, string> = {
  '*': 'red', 'user:': 'blue', 'client:': 'green', 'scope:': 'purple',
  'audit:': 'orange', 'role:': 'cyan', 'lockout:': 'magenta', 'config:': 'geekblue',
};

function getPermColor(perm: string): string {
  for (const [prefix, color] of Object.entries(PERM_COLORS)) {
    if (perm.startsWith(prefix) || perm === prefix) return color;
  }
  return 'default';
}

export default function RolesPage() {
  const { t } = useTranslation();
  const [roles, setRoles] = useState<RoleDefinition[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchRoles = async () => {
    setLoading(true);
    try { setRoles(await listRoles()); } catch { /* ignore */ }
    finally { setLoading(false); }
  };

  useEffect(() => { fetchRoles(); }, []);

  const columns: ColumnsType<RoleDefinition> = [
    { title: t('roles.role'), dataIndex: 'name', key: 'name', width: 160, render: (name: string) => <Text strong>{name}</Text> },
    { title: t('common.description'), dataIndex: 'description', key: 'description', width: 260 },
    {
      title: t('roles.permissions'), dataIndex: 'permissions', key: 'permissions',
      render: (perms: string[]) => (
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
          {perms.map((p) => <Tooltip key={p} title={p}><Tag color={getPermColor(p)} style={{ marginBottom: 2 }}>{p}</Tag></Tooltip>)}
        </div>
      ),
    },
  ];

  if (loading && roles.length === 0) return <Spin size="large" />;

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <Text strong style={{ fontSize: 20 }}>{t('roles.title')}</Text>
        <Button icon={<ReloadOutlined />} onClick={fetchRoles}>{t('common.refresh')}</Button>
      </div>
      <Text type="secondary" style={{ display: 'block', marginBottom: 12 }}>
        {t('roles.helpPrefix')} <Text code>config/roles.json</Text>{t('roles.helpMiddle')} <Text code>metadata_admin.roles</Text> {t('roles.helpSuffix')}
      </Text>
      <Table columns={columns} dataSource={roles} rowKey="name" loading={loading} pagination={false} size="middle" />
    </div>
  );
}
