import { useEffect, useState } from 'react';
import { Table, Tag, Typography, Switch, Button, InputNumber, Space, message, Spin } from 'antd';
import { ReloadOutlined, SaveOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { ColumnsType } from 'antd/es/table';
import {
  getRateLimitConfig, updateRateLimitConfig,
  type RateLimitConfig, type RateLimitRule,
} from '../../../services/admin';

const { Text } = Typography;
const METHOD_COLORS: Record<string, string> = { POST: 'orange', GET: 'green', '*': 'blue' };

export default function RateLimitPage() {
  const { t } = useTranslation();
  const [config, setConfig] = useState<RateLimitConfig | null>(null);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [dirty, setDirty] = useState(false);

  const fetchConfig = async () => {
    setLoading(true);
    try { setConfig(await getRateLimitConfig()); setDirty(false); }
    catch { message.error(t('rateLimit.msg.loadFailed')); }
    finally { setLoading(false); }
  };

  useEffect(() => { fetchConfig(); }, []);

  const handleToggle = (enabled: boolean) => {
    if (!config) return;
    setConfig({ ...config, enabled });
    setDirty(true);
  };

  const handleRuleChange = (index: number, field: keyof RateLimitRule, value: unknown) => {
    if (!config) return;
    const rules = [...config.rules];
    rules[index] = { ...rules[index], [field]: value };
    setConfig({ ...config, rules });
    setDirty(true);
  };

  const handleSave = async () => {
    if (!config) return;
    setSaving(true);
    try { await updateRateLimitConfig(config); message.success(t('rateLimit.msg.saved')); setDirty(false); }
    catch { message.error(t('rateLimit.msg.saveFailed')); }
    finally { setSaving(false); }
  };

  const columns: ColumnsType<RateLimitRule> = [
    { title: t('rateLimit.rule'), dataIndex: 'name', key: 'name', width: 140, render: (name: string) => <Text strong>{name}</Text> },
    { title: t('rateLimit.pattern'), dataIndex: 'pattern', key: 'pattern', width: 220, render: (p: string) => <Text code>{p}</Text> },
    { title: t('rateLimit.method'), dataIndex: 'method', key: 'method', width: 80, render: (m: string) => <Tag color={METHOD_COLORS[m] || 'default'}>{m}</Tag> },
    { title: t('rateLimit.key'), dataIndex: 'key', key: 'key', width: 100, render: (k: string) => <Tag>{k}</Tag> },
    {
      title: t('rateLimit.limit'), dataIndex: 'limit', key: 'limit', width: 120,
      render: (val: number, _r: RateLimitRule, index: number) => (
        <InputNumber size="small" min={1} max={100000} value={val} onChange={(v) => handleRuleChange(index, 'limit', v || val)} style={{ width: 80 }} />
      ),
    },
    { title: t('rateLimit.window'), dataIndex: 'window', key: 'window', width: 80, render: (w: string) => <Tag color="cyan">{w}</Tag> },
    { title: t('common.description'), dataIndex: 'description', key: 'description', ellipsis: true },
  ];

  if (loading && !config) return <Spin size="large" />;

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <Text strong style={{ fontSize: 20 }}>{t('rateLimit.title')}</Text>
        <Space>
          {dirty && <Button type="primary" icon={<SaveOutlined />} onClick={handleSave} loading={saving}>{t('common.save')}</Button>}
          <Button icon={<ReloadOutlined />} onClick={fetchConfig}>{t('common.refresh')}</Button>
        </Space>
      </div>
      <Space style={{ marginBottom: 16 }}>
        <Text>{t('rateLimit.enabledLabel')}</Text>
        <Switch checked={config?.enabled} onChange={handleToggle} />
      </Space>
      <Table columns={columns} dataSource={config?.rules || []} rowKey="name" loading={loading} pagination={false} size="small" />
      <Text type="secondary" style={{ display: 'block', marginTop: 12 }}>{t('rateLimit.helpText')}</Text>
    </div>
  );
}
