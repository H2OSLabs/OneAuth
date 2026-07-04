import { useEffect, useState } from 'react';
import { Card, Row, Col, Tag, Typography, Descriptions, Spin, Button } from 'antd';
import { CheckCircleOutlined, CloseCircleOutlined, ReloadOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { getSystemConfig, type SystemConfig } from '../../../services/admin';

const { Text } = Typography;

function BoolTag({ value, trueText, falseText }: { value: boolean; trueText: string; falseText: string }) {
  return value
    ? <Tag icon={<CheckCircleOutlined />} color="success">{trueText}</Tag>
    : <Tag icon={<CloseCircleOutlined />} color="default">{falseText}</Tag>;
}

export default function SystemPage() {
  const { t } = useTranslation();
  const [config, setConfig] = useState<SystemConfig | null>(null);
  const [loading, setLoading] = useState(true);

  const fetchConfig = async () => {
    setLoading(true);
    try { setConfig(await getSystemConfig()); } catch { /* ignore */ }
    finally { setLoading(false); }
  };

  useEffect(() => { fetchConfig(); }, []);

  if (loading) return <Spin size="large" />;
  if (!config) return <Text type="secondary">{t('system.notAvailable')}</Text>;

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <Text strong style={{ fontSize: 20 }}>{t('system.title')}</Text>
        <Button icon={<ReloadOutlined />} onClick={fetchConfig}>{t('common.refresh')}</Button>
      </div>
      <Row gutter={16}>
        <Col span={12}>
          <Card title={t('system.accountLockout')} size="small">
            <Descriptions column={1} size="small">
              <Descriptions.Item label={t('common.status')}><BoolTag value={config.lockout.enabled} trueText={t('common.enabled')} falseText={t('common.disabled')} /></Descriptions.Item>
              <Descriptions.Item label={t('system.threshold')}>{t('system.failures', { count: config.lockout.threshold })}</Descriptions.Item>
              <Descriptions.Item label={t('system.duration')}>{config.lockout.duration}</Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>
        <Col span={12}>
          <Card title={t('system.rateLimiting')} size="small">
            <Descriptions column={1} size="small">
              <Descriptions.Item label={t('common.status')}><BoolTag value={config.ratelimit.enabled} trueText={t('common.enabled')} falseText={t('common.disabled')} /></Descriptions.Item>
              <Descriptions.Item label={t('system.rules')}>{t('system.rulesCount', { count: config.ratelimit.rules_count })}</Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>
      </Row>
      <Row gutter={16} style={{ marginTop: 16 }}>
        <Col span={12}>
          <Card title={t('system.rbac')} size="small">
            <Descriptions column={1} size="small">
              <Descriptions.Item label={t('common.status')}><BoolTag value={config.rbac.enabled} trueText={t('common.enabled')} falseText={t('common.disabled')} /></Descriptions.Item>
              <Descriptions.Item label={t('system.rolesCount')}>{t('system.rolesDefinedCount', { count: config.rbac.roles_count })}</Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>
        <Col span={12}>
          <Card title={t('system.auditLogging')} size="small">
            <Descriptions column={1} size="small">
              <Descriptions.Item label={t('common.status')}><BoolTag value={config.audit.enabled} trueText={t('common.enabled')} falseText={t('common.disabled')} /></Descriptions.Item>
              <Descriptions.Item label={t('system.database')}><BoolTag value={config.audit.dsn_configured} trueText={t('common.configured')} falseText={t('common.notConfigured')} /></Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>
      </Row>
      {config.config_files && config.config_files.length > 0 && (
        <Card title={t('system.configFiles')} size="small" style={{ marginTop: 16 }}>
          {config.config_files.map((f) => (
            <div key={f.name} style={{ marginBottom: 8 }}>
              <Text strong>{f.name}</Text>{' '}
              <Text code style={{ fontSize: 11 }}>{f.path}</Text>{' '}
              <BoolTag value={f.loaded} trueText={t('common.loaded')} falseText={t('common.notFound')} />
              {f.last_modified && <Text type="secondary" style={{ fontSize: 11 }}> {t('system.modified')}{new Date(f.last_modified).toLocaleString()}</Text>}
              {f.error && <Tag color="red">{f.error}</Tag>}
            </div>
          ))}
        </Card>
      )}
    </div>
  );
}
