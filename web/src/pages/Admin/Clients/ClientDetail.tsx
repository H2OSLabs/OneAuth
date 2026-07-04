import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Card, Descriptions, Tag, Button, Space, Spin, message, Modal, Form, Input, Select, Switch, Typography, Popconfirm } from 'antd';
import { ArrowLeftOutlined, DeleteOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { getClient, updateClient, deleteClient, listScopes, type HydraClient, type ScopeDefinition } from '../../../services/admin';

const { Text } = Typography;
const GRANT_TYPES = ['authorization_code', 'client_credentials', 'refresh_token', 'implicit'];
const RESPONSE_TYPES = ['code', 'token', 'id_token'];
const TOKEN_AUTH_METHODS = ['client_secret_basic', 'client_secret_post', 'none'];

export default function ClientDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { t } = useTranslation();

  const [client, setClient] = useState<HydraClient | null>(null);
  const [loading, setLoading] = useState(true);
  const [editModalOpen, setEditModalOpen] = useState(false);
  const [availableScopes, setAvailableScopes] = useState<ScopeDefinition[]>([]);
  const [form] = Form.useForm();

  const fetchScopes = async () => { try { setAvailableScopes(await listScopes()); } catch { /* ignore */ } };
  const fetchClient = async () => {
    if (!id) return;
    setLoading(true);
    try { setClient(await getClient(id)); } catch { message.error(t('clients.msg.loadFailed')); }
    finally { setLoading(false); }
  };

  useEffect(() => { fetchClient(); fetchScopes(); }, [id]);

  const handleEdit = () => {
    if (!client) return;
    form.setFieldsValue({
      client_name: client.client_name || '', redirect_uris: (client.redirect_uris || []).join('\n'),
      grant_types: client.grant_types || [], response_types: client.response_types || [],
      scope: client.scope ? client.scope.split(/\s+/).filter(Boolean) : [],
      token_endpoint_auth_method: client.token_endpoint_auth_method || 'client_secret_basic',
      client_uri: client.client_uri || '',
      skip_consent: !!client.skip_consent,
      skip_logout_consent: !!client.skip_logout_consent,
    });
    setEditModalOpen(true);
  };

  const handleSave = async () => {
    if (!client || !id) return;
    try {
      const values = await form.validateFields();
      const payload: Partial<HydraClient> = {
        ...client, client_name: values.client_name,
        redirect_uris: values.redirect_uris ? values.redirect_uris.split('\n').map((s: string) => s.trim()).filter(Boolean) : [],
        grant_types: values.grant_types, response_types: values.response_types,
        scope: Array.isArray(values.scope) ? values.scope.join(' ') : (values.scope || ''),
        token_endpoint_auth_method: values.token_endpoint_auth_method,
        client_uri: values.client_uri || undefined,
        skip_consent: !!values.skip_consent,
        skip_logout_consent: !!values.skip_logout_consent,
      };
      delete payload.client_secret;
      await updateClient(id, payload);
      message.success(t('clients.msg.updated')); setEditModalOpen(false); fetchClient();
    } catch (err: unknown) {
      const detail = (err as { response?: { data?: { error?: string } } })?.response?.data?.error;
      message.error(detail || t('clients.msg.updateFailed'));
    }
  };

  if (loading) return <Spin size="large" />;
  if (!client) return <Text>{t('clients.notFound')}</Text>;

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/admin/clients')}>{t('common.back')}</Button>
      </Space>
      <Card title={t('clients.detail.title')} extra={
        <Space>
          <Button onClick={handleEdit}>{t('common.edit')}</Button>
          <Popconfirm title={`${t('clients.deleteConfirm')}\n${client.client_name || client.client_id}`} description={t('clients.deleteDesc')} onConfirm={async () => {
            try { await deleteClient(id!); message.success(t('clients.msg.deleted')); navigate('/admin/clients'); }
            catch { message.error(t('clients.msg.deleteFailed')); }
          }}>
            <Button danger icon={<DeleteOutlined />}>{t('common.delete')}</Button>
          </Popconfirm>
        </Space>
      }>
        <Descriptions column={2} bordered size="small">
          <Descriptions.Item label={t('clients.clientId')} span={2}><Text copyable style={{ fontFamily: 'monospace' }}>{client.client_id}</Text></Descriptions.Item>
          <Descriptions.Item label={t('clients.clientName')} span={2}>{client.client_name || '-'}</Descriptions.Item>
          <Descriptions.Item label={t('clients.clientUri')} span={2}>{client.client_uri || '-'}</Descriptions.Item>
          <Descriptions.Item label={t('clients.scope')} span={2}>{client.scope || '-'}</Descriptions.Item>
          <Descriptions.Item label={t('clients.grantTypes')} span={2}><Space wrap>{(client.grant_types || []).map((g) => <Tag key={g}>{g}</Tag>)}</Space></Descriptions.Item>
          <Descriptions.Item label={t('clients.responseTypes')} span={2}><Space wrap>{(client.response_types || []).map((r) => <Tag key={r}>{r}</Tag>)}</Space></Descriptions.Item>
          <Descriptions.Item label={t('clients.tokenAuthMethod')}>{client.token_endpoint_auth_method || '-'}</Descriptions.Item>
          <Descriptions.Item label={t('clients.skipConsent')}><Tag color={client.skip_consent ? 'green' : 'default'}>{client.skip_consent ? t('common.yes') : t('common.no')}</Tag></Descriptions.Item>
          <Descriptions.Item label={t('clients.skipLogoutConsent')}><Tag color={client.skip_logout_consent ? 'green' : 'default'}>{client.skip_logout_consent ? t('common.yes') : t('common.no')}</Tag></Descriptions.Item>
          <Descriptions.Item label={t('users.created')}>{client.created_at ? new Date(client.created_at).toLocaleString() : '-'}</Descriptions.Item>
          <Descriptions.Item label={t('clients.redirectUris')} span={2}>
            {(client.redirect_uris || []).map((uri) => <div key={uri} style={{ fontFamily: 'monospace', fontSize: 12 }}>{uri}</div>)}
            {(!client.redirect_uris || client.redirect_uris.length === 0) && '-'}
          </Descriptions.Item>
        </Descriptions>
        {client.metadata && Object.keys(client.metadata).length > 0 && (
          <div style={{ marginTop: 24 }}>
            <h4>{t('clients.detail.metadata')}</h4>
            <Text code>{JSON.stringify(client.metadata, null, 2)}</Text>
          </div>
        )}
      </Card>

      <Modal title={t('common.edit') + ' ' + t('clients.clientName')} open={editModalOpen} onOk={handleSave} onCancel={() => setEditModalOpen(false)} width={600}>
        <Form form={form} layout="vertical">
          <Form.Item name="client_name" label={t('clients.clientName')} rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="client_uri" label={t('clients.clientUri')}><Input placeholder={t('clients.createModal.uriPlaceholder')} /></Form.Item>
          <Form.Item name="redirect_uris" label={t('clients.redirectUrisLabel')}><Input.TextArea rows={3} style={{ fontFamily: 'monospace' }} /></Form.Item>
          <Form.Item name="grant_types" label={t('clients.grantTypes')}><Select mode="multiple" options={GRANT_TYPES.map((g) => ({ label: g, value: g }))} /></Form.Item>
          <Form.Item name="response_types" label={t('clients.responseTypes')}><Select mode="multiple" options={RESPONSE_TYPES.map((r) => ({ label: r, value: r }))} /></Form.Item>
          <Form.Item name="scope" label={t('clients.scope')}>
            <Select mode="multiple" placeholder={t('clients.scopePlaceholder')} options={availableScopes.map((s) => ({ label: `${s.name}${s.description ? ' — ' + s.description : ''}`, value: s.name }))} />
          </Form.Item>
          <Form.Item name="token_endpoint_auth_method" label={t('clients.tokenAuthMethod')}><Select options={TOKEN_AUTH_METHODS.map((m) => ({ label: m, value: m }))} /></Form.Item>
          <Form.Item name="skip_consent" label={t('clients.skipConsent')} valuePropName="checked" extra={t('clients.skipConsentExtra')}>
            <Switch />
          </Form.Item>
          <Form.Item name="skip_logout_consent" label={t('clients.skipLogoutConsent')} valuePropName="checked" extra={t('clients.skipLogoutConsentExtra')}>
            <Switch />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
