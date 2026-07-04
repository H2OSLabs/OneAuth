import { useEffect, useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { Table, Input, Button, Tag, Space, Popconfirm, message, Typography } from 'antd';
import { ReloadOutlined, SearchOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { ColumnsType } from 'antd/es/table';
import { listIdentities, deleteIdentity, setIdentityState, type KratosIdentity } from '../../../services/admin';

const { Text } = Typography;

export default function UsersPage() {
  const navigate = useNavigate();
  const { t } = useTranslation();
  const [users, setUsers] = useState<KratosIdentity[]>([]);
  const [loading, setLoading] = useState(false);
  const [total, setTotal] = useState(0);
  const [pageSize] = useState(20);
  const [searchQuery, setSearchQuery] = useState('');
  const [pageToken, setPageToken] = useState<string | undefined>();
  const [nextPageToken, setNextPageToken] = useState<string | undefined>();
  const [pageTokenStack, setPageTokenStack] = useState<string[]>([]);

  const fetchUsers = useCallback(async (token?: string, search?: string) => {
    setLoading(true);
    try {
      const result = await listIdentities({ page_size: pageSize, page_token: token, credentials_identifier: search || undefined });
      setUsers(result.identities); setTotal(result.total_count); setNextPageToken(result.next_page_token);
    } catch { message.error(t('users.msg.loadFailed')); }
    finally { setLoading(false); }
  }, [pageSize, t]);

  useEffect(() => { fetchUsers(pageToken, searchQuery); }, [fetchUsers, pageToken, searchQuery]);

  const handleSearch = (value: string) => {
    let q = value.trim();
    // 纯数字开头 → 视为手机号，自动补 +86 前缀
    if (/^\d/.test(q)) q = '+86' + q;
    setSearchQuery(q); setPageToken(undefined); setPageTokenStack([]);
  };
  const handleNextPage = () => { if (nextPageToken) { setPageTokenStack((prev) => [...prev, pageToken || '']); setPageToken(nextPageToken); } };
  const handlePrevPage = () => { setPageTokenStack((prev) => { const next = [...prev]; const prevToken = next.pop(); setPageToken(prevToken || undefined); return next; }); };

  const handleToggleState = async (id: string, currentState: string) => {
    const newState = currentState === 'active' ? 'inactive' : 'active';
    try {
      await setIdentityState(id, newState);
      message.success(newState === 'active' ? t('users.msg.activated') : t('users.msg.deactivated'));
      fetchUsers(pageToken, searchQuery);
    } catch { message.error(t('users.msg.operationFailed')); }
  };

  const handleDelete = async (id: string) => {
    try { await deleteIdentity(id); message.success(t('users.msg.deleted')); fetchUsers(pageToken, searchQuery); }
    catch (err: unknown) {
      const status = (err as { response?: { status?: number } })?.response?.status;
      message.error(status === 403 ? t('users.msg.cannotDeleteSelf') : t('users.msg.deleteFailed'));
    }
  };

  const columns: ColumnsType<KratosIdentity> = [
    {
      title: t('users.user'), key: 'user',
      render: (_, record) => (
        <div>
          <div><Text strong>{record.traits.display_name || record.traits.username || record.traits.email || record.traits.phone || '-'}</Text></div>
          <Text type="secondary" style={{ fontSize: 12 }}>{record.id.slice(0, 8)}...</Text>
        </div>
      ),
    },
    { title: t('users.email'), key: 'email', render: (_, record) => record.traits.email || '-' },
    { title: t('users.phone'), key: 'phone', render: (_, record) => record.traits.phone || '-' },
    {
      title: t('users.state'), key: 'state', width: 100,
      render: (_, record) => <Tag color={record.state === 'active' ? 'green' : 'red'}>{record.state === 'active' ? t('common.active') : t('common.inactive')}</Tag>,
    },
    { title: t('users.created'), key: 'created_at', width: 160, render: (_, record) => new Date(record.created_at).toLocaleString() },
    {
      title: t('common.actions'), key: 'actions', width: 200,
      render: (_, record) => (
        <Space size="small">
          <Button size="small" onClick={() => navigate(`/admin/users/${record.id}`)}>{t('common.detail')}</Button>
          <Button size="small" onClick={() => handleToggleState(record.id, record.state)}>
            {record.state === 'active' ? t('users.deactivate') : t('users.activate')}
          </Button>
          <Popconfirm title={`${t('users.deleteConfirm')}\n${record.traits.email || record.traits.phone || record.id.slice(0, 8)}`} onConfirm={() => handleDelete(record.id)}>
            <Button size="small" danger>{t('common.delete')}</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <h2 style={{ margin: 0 }}>{t('users.title')}</h2>
        <Space>
          <Input.Search placeholder={t('users.searchPlaceholder')} onSearch={handleSearch} allowClear style={{ width: 280 }} prefix={<SearchOutlined />} />
          <Button icon={<ReloadOutlined />} onClick={() => fetchUsers(pageToken, searchQuery)}>{t('common.refresh')}</Button>
        </Space>
      </div>
      <Table columns={columns} dataSource={users} rowKey="id" loading={loading} pagination={false} size="middle" />
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 16 }}>
        <Text type="secondary">{t('users.total', { count: total })}</Text>
        <Space>
          <Button disabled={pageTokenStack.length === 0} onClick={handlePrevPage}>{t('users.previous')}</Button>
          <Button disabled={!nextPageToken} onClick={handleNextPage}>{t('users.next')}</Button>
        </Space>
      </div>
    </div>
  );
}
