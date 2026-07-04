import { useCallback, useEffect, useState } from 'react';
import { Table, Select, DatePicker, Input, Button, Space, Tag, Typography, Drawer } from 'antd';
import { ReloadOutlined, SearchOutlined, DownloadOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { listAuditLogs, exportAuditLogs, type AuditLog, type AuditLogFilter } from '../../../services/admin';
import dayjs from 'dayjs';

const { Text } = Typography;
const { RangePicker } = DatePicker;

function getActionColor(action: string): string {
  if (action.includes('delete')) return 'red';
  if (action.includes('create')) return 'green';
  if (action.includes('block')) return 'orange';
  if (action.includes('update')) return 'blue';
  if (action.includes('login')) return 'purple';
  if (action.includes('unlock')) return 'cyan';
  return 'default';
}

export default function AuditLogsPage() {
  const { t } = useTranslation();
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(1);
  const [perPage] = useState(20);
  const [selectedLog, setSelectedLog] = useState<AuditLog | null>(null);
  const [action, setAction] = useState('');
  const [resource, setResource] = useState('');
  const [dateRange, setDateRange] = useState<[dayjs.Dayjs, dayjs.Dayjs] | null>(null);
  const [searchText, setSearchText] = useState('');

  const actionOptions = [
    { label: t('auditLogs.filters.allActions'), value: '' },
    { label: t('auditLogs.filters.userUpdate'), value: 'user.update' },
    { label: t('auditLogs.filters.userDelete'), value: 'user.delete' },
    { label: t('auditLogs.filters.userBlock'), value: 'user.block' },
    { label: t('auditLogs.filters.userUnblock'), value: 'user.unblock' },
    { label: t('auditLogs.filters.clientCreate'), value: 'client.create' },
    { label: t('auditLogs.filters.clientUpdate'), value: 'client.update' },
    { label: t('auditLogs.filters.clientDelete'), value: 'client.delete' },
    { label: t('auditLogs.filters.scopeCreate'), value: 'scope.create' },
    { label: t('auditLogs.filters.scopeUpdate'), value: 'scope.update' },
    { label: t('auditLogs.filters.scopeDelete'), value: 'scope.delete' },
    { label: t('auditLogs.filters.adminLogin'), value: 'admin.login' },
    { label: t('auditLogs.filters.lockoutUnlock'), value: 'lockout.unlock' },
  ];

  const resourceOptions = [
    { label: t('auditLogs.filters.allResources'), value: '' },
    { label: t('auditLogs.filters.user'), value: 'user' },
    { label: t('auditLogs.filters.client'), value: 'client' },
    { label: t('auditLogs.filters.scope'), value: 'scope' },
  ];

  const fetchLogs = useCallback(async () => {
    setLoading(true);
    try {
      const filter: AuditLogFilter = { page, per_page: perPage };
      if (action) filter.action = action;
      if (resource) filter.resource = resource;
      if (dateRange) { filter.start_date = dateRange[0].format('YYYY-MM-DD'); filter.end_date = dateRange[1].format('YYYY-MM-DD'); }
      if (searchText.trim()) filter.actor_id = searchText.trim();
      const result = await listAuditLogs(filter);
      setLogs(result.logs); setTotal(result.total);
    } catch { console.error('Failed to fetch audit logs'); }
    finally { setLoading(false); }
  }, [page, perPage, action, resource, dateRange, searchText]);

  useEffect(() => { fetchLogs(); }, [fetchLogs]);

  const handleExport = async () => {
    try {
      const filter: AuditLogFilter = {};
      if (action) filter.action = action;
      if (resource) filter.resource = resource;
      if (dateRange) { filter.start_date = dateRange[0].format('YYYY-MM-DD'); filter.end_date = dateRange[1].format('YYYY-MM-DD'); }
      if (searchText.trim()) filter.actor_id = searchText.trim();
      const blob = await exportAuditLogs(filter);
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url; a.download = `audit-logs-${new Date().toISOString().slice(0, 10)}.csv`; a.click();
      window.URL.revokeObjectURL(url);
    } catch {
      const json = JSON.stringify(logs, null, 2);
      const blob = new Blob([json], { type: 'application/json' });
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url; a.download = `audit-logs-${new Date().toISOString().slice(0, 10)}.json`; a.click();
      window.URL.revokeObjectURL(url);
    }
  };

  const columns = [
    { title: t('auditLogs.time'), dataIndex: 'timestamp', key: 'timestamp', width: 180, render: (ts: string) => dayjs(ts).format('YYYY-MM-DD HH:mm:ss') },
    { title: t('auditLogs.actor'), dataIndex: 'actor_email', key: 'actor_email', width: 200, render: (email: string, record: AuditLog) => email || record.actor_id?.slice(0, 8) || '-' },
    { title: t('auditLogs.action'), dataIndex: 'action', key: 'action', width: 150, render: (act: string) => <Tag color={getActionColor(act)}>{act}</Tag> },
    { title: t('auditLogs.resource'), dataIndex: 'resource', key: 'resource', width: 100, render: (res: string) => <Tag>{res}</Tag> },
    { title: t('auditLogs.resourceId'), dataIndex: 'resource_id', key: 'resource_id', width: 260, ellipsis: true, render: (id: string) => <Text copyable={{ text: id }} style={{ fontSize: 12 }}>{id || '-'}</Text> },
    { title: t('auditLogs.ip'), dataIndex: 'ip_address', key: 'ip_address', width: 140 },
    { title: '', key: 'detail', width: 80, render: (_: unknown, record: AuditLog) => record.detail ? <Button type="link" size="small" onClick={() => setSelectedLog(record)}>{t('common.detail')}</Button> : null },
  ];

  return (
    <div>
      <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <Text strong style={{ fontSize: 20 }}>{t('auditLogs.title')}</Text>
        <Space>
          <Button icon={<DownloadOutlined />} onClick={handleExport}>{t('common.export')}</Button>
          <Button icon={<ReloadOutlined />} onClick={fetchLogs}>{t('common.refresh')}</Button>
        </Space>
      </div>
      <Space wrap style={{ marginBottom: 16 }}>
        <Select style={{ width: 160 }} value={action} onChange={(v) => { setAction(v); setPage(1); }} options={actionOptions} />
        <Select style={{ width: 140 }} value={resource} onChange={(v) => { setResource(v); setPage(1); }} options={resourceOptions} />
        <RangePicker value={dateRange} onChange={(dates) => { setDateRange(dates as [dayjs.Dayjs, dayjs.Dayjs] | null); setPage(1); }} />
        <Input placeholder={t('auditLogs.actorIdPlaceholder')} value={searchText} onChange={(e) => setSearchText(e.target.value)} onPressEnter={() => { setPage(1); fetchLogs(); }} style={{ width: 200 }} suffix={<SearchOutlined onClick={() => { setPage(1); fetchLogs(); }} style={{ cursor: 'pointer' }} />} />
      </Space>
      <Table dataSource={logs} columns={columns} rowKey="id" loading={loading} size="small" pagination={{
        current: page, pageSize: perPage, total, showTotal: (t_count) => t('auditLogs.totalRecords', { count: t_count }), onChange: (p) => setPage(p), showSizeChanger: false,
      }} />
      <Drawer title={t('auditLogs.drawerTitle')} open={!!selectedLog} onClose={() => setSelectedLog(null)} width={500}>
        {selectedLog && (
          <div>
            <p><strong>{t('auditLogs.time')}:</strong> {dayjs(selectedLog.timestamp).format('YYYY-MM-DD HH:mm:ss')}</p>
            <p><strong>{t('auditLogs.actor')}:</strong> {selectedLog.actor_email || selectedLog.actor_id}</p>
            <p><strong>{t('auditLogs.action')}:</strong> <Tag color={getActionColor(selectedLog.action)}>{selectedLog.action}</Tag></p>
            <p><strong>{t('auditLogs.resource')}:</strong> {selectedLog.resource} / {selectedLog.resource_id}</p>
            <p><strong>{t('auditLogs.ip')}:</strong> {selectedLog.ip_address}</p>
            <p><strong>{t('auditLogs.userAgent')}:</strong> <Text type="secondary" style={{ fontSize: 12 }}>{selectedLog.user_agent}</Text></p>
            {selectedLog.detail && (
              <>
                <p><strong>{t('common.detail')}:</strong></p>
                <pre style={{ background: '#f5f5f5', padding: 12, borderRadius: 4, fontSize: 12, overflow: 'auto' }}>{JSON.stringify(selectedLog.detail, null, 2)}</pre>
              </>
            )}
          </div>
        )}
      </Drawer>
    </div>
  );
}
