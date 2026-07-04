import { useCallback, useEffect, useState } from 'react';
import { Table, Button, Space, Input, Popconfirm, message, Tag, Typography, Card, Empty } from 'antd';
import { ReloadOutlined, UnlockOutlined, SearchOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import {
  listLockedAccounts,
  getLockoutStatus,
  unlockAccount,
  type LockoutStatus,
} from '../../../services/admin';

const { Text } = Typography;

export default function LockoutPage() {
  const { t } = useTranslation();
  const [locked, setLocked] = useState<LockoutStatus[]>([]);
  const [loading, setLoading] = useState(false);
  const [searchId, setSearchId] = useState('');
  const [searchResult, setSearchResult] = useState<LockoutStatus | null>(null);

  const fetchLocked = useCallback(async () => {
    setLoading(true);
    try {
      const data = await listLockedAccounts();
      setLocked(data || []);
    } catch {
      message.error(t('lockout.msg.loadFailed'));
    } finally {
      setLoading(false);
    }
  }, [t]);

  useEffect(() => { fetchLocked(); }, [fetchLocked]);

  const handleUnlock = async (identifier: string) => {
    try {
      await unlockAccount(identifier);
      message.success(t('lockout.msg.unlocked', { id: identifier }));
      fetchLocked();
      setSearchResult(null);
    } catch {
      message.error(t('lockout.msg.unlockFailed'));
    }
  };

  const handleSearch = async () => {
    if (!searchId.trim()) return;
    try {
      const status = await getLockoutStatus(searchId.trim());
      setSearchResult(status);
    } catch {
      message.error(t('lockout.msg.queryFailed'));
    }
  };

  const columns = [
    {
      title: t('lockout.identifier'),
      dataIndex: 'identifier',
      key: 'identifier',
      render: (id: string) => <Text copyable>{id}</Text>,
    },
    {
      title: t('lockout.failures'),
      dataIndex: 'failures',
      key: 'failures',
      width: 100,
      render: (n: number) => <Tag color="red">{n}</Tag>,
    },
    {
      title: t('lockout.lockedUntil'),
      dataIndex: 'locked_until',
      key: 'locked_until',
      width: 200,
      render: (val: string) => val ? new Date(val).toLocaleString() : '-',
    },
    {
      title: t('lockout.remaining'),
      dataIndex: 'remaining_seconds',
      key: 'remaining_seconds',
      width: 120,
      render: (s: number) => s > 0 ? `${Math.ceil(s / 60)} min` : '-',
    },
    {
      title: t('common.actions'),
      key: 'actions',
      width: 120,
      render: (_: unknown, record: LockoutStatus) => (
        <Popconfirm title={t('lockout.unlockConfirm', { id: record.identifier })} onConfirm={() => handleUnlock(record.identifier)}>
          <Button size="small" icon={<UnlockOutlined />}>{t('common.unlock')}</Button>
        </Popconfirm>
      ),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <Text strong style={{ fontSize: 20 }}>{t('lockout.title')}</Text>
        <Button icon={<ReloadOutlined />} onClick={fetchLocked}>{t('common.refresh')}</Button>
      </div>

      <Card size="small" style={{ marginBottom: 16 }}>
        <Space>
          <Input
            placeholder={t('lockout.searchPlaceholder')}
            value={searchId}
            onChange={(e) => setSearchId(e.target.value)}
            onPressEnter={handleSearch}
            style={{ width: 300 }}
            suffix={<SearchOutlined onClick={handleSearch} style={{ cursor: 'pointer' }} />}
          />
        </Space>
        {searchResult && (
          <div style={{ marginTop: 12 }}>
            <Space>
              <Text>
                <Text strong>{searchResult.identifier}</Text>:
                {' '}{t('lockout.failures')}: <Tag color={searchResult.failures > 0 ? 'orange' : 'default'}>{searchResult.failures}</Tag>
                {searchResult.locked ? (
                  <>
                    <Tag color="red">{t('lockout.locked')}</Tag>
                    ({t('lockout.lockedUntil')}: {new Date(searchResult.locked_until!).toLocaleString()})
                    <Popconfirm title={t('lockout.unlockThisAccount')} onConfirm={() => handleUnlock(searchResult.identifier)}>
                      <Button size="small" type="primary" icon={<UnlockOutlined />}>{t('common.unlock')}</Button>
                    </Popconfirm>
                  </>
                ) : (
                  <Tag color="green">{t('lockout.ok')}</Tag>
                )}
              </Text>
            </Space>
          </div>
        )}
      </Card>

      <Text type="secondary" style={{ display: 'block', marginBottom: 8 }}>
        {t('lockout.lockedCount', { count: locked.length })}
      </Text>

      {locked.length === 0 ? (
        <Empty description={t('lockout.noLocked')} />
      ) : (
        <Table columns={columns} dataSource={locked} rowKey="identifier" loading={loading} pagination={false} size="small" />
      )}
    </div>
  );
}
