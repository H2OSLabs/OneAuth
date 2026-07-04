import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Table, Button, Space, Popconfirm, message, Tag, Modal, Form, Input, Select, Switch, Typography } from 'antd';
import { PlusOutlined, ReloadOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { ColumnsType } from 'antd/es/table';
import { listClients, createClient, deleteClient, listScopes, type HydraClient, type ScopeDefinition } from '../../../services/admin';

const { Text } = Typography;
const GRANT_TYPES = ['authorization_code', 'client_credentials', 'refresh_token', 'implicit'];
const RESPONSE_TYPES = ['code', 'token', 'id_token'];
const TOKEN_AUTH_METHODS = ['client_secret_basic', 'client_secret_post', 'none'];

export default function ClientsPage() {
  const navigate = useNavigate();
  const { t } = useTranslation();
  const [clients, setClients] = useState<HydraClient[]>([]);
  const [loading, setLoading] = useState(false);
  const [createModalOpen, setCreateModalOpen] = useState(false);
  const [secretModal, setSecretModal] = useState<{ id: string; secret: string } | null>(null);
  const [availableScopes, setAvailableScopes] = useState<ScopeDefinition[]>([]);
  const [form] = Form.useForm();

  const fetchScopes = async () => { try { setAvailableScopes(await listScopes()); } catch { /* ignore */ } };
  const fetchClients = async () => {
    setLoading(true);
    try { setClients(await listClients()); } catch { message.error(t('clients.msg.loadFailed')); }
    finally { setLoading(false); }
  };

  useEffect(() => { fetchClients(); fetchScopes(); }, []);

  const handleCreate = async () => {
    try {
      const values = await form.validateFields();
      const scopeValue = Array.isArray(values.scope) ? values.scope.join(' ') : (values.scope || 'openid profile offline');
      const payload: Record<string, unknown> = {
        client_name: values.client_name,
        redirect_uris: values.redirect_uris ? values.redirect_uris.split('\n').map((s: string) => s.trim()).filter(Boolean) : [],
        grant_types: values.grant_types || ['authorization_code', 'refresh_token'],
        response_types: values.response_types || ['code'],
        scope: scopeValue,
        token_endpoint_auth_method: values.token_endpoint_auth_method || 'client_secret_basic',
      };
      if (values.client_id) payload.client_id = values.client_id;
      if (values.client_uri) payload.client_uri = values.client_uri;
      if (values.skip_consent) payload.skip_consent = true;
      if (values.skip_logout_consent) payload.skip_logout_consent = true;
      const created = await createClient(payload as Partial<HydraClient>);
      message.success(t('clients.msg.created')); setCreateModalOpen(false); form.resetFields();
      if (created.client_secret) setSecretModal({ id: created.client_id, secret: created.client_secret });
      fetchClients();
    } catch (err: unknown) {
      const detail = (err as { response?: { data?: { error?: string } } })?.response?.data?.error;
      message.error(detail || t('clients.msg.createFailed'));
    }
  };

  const handleDelete = async (id: string) => {
    try { await deleteClient(id); message.success(t('clients.msg.deleted')); fetchClients(); }
    catch { message.error(t('clients.msg.deleteFailed')); }
  };

  const columns: ColumnsType<HydraClient> = [
    { title: t('clients.clientId'), key: 'client_id', render: (_, record) => <Text copyable={{ text: record.client_id }} style={{ fontSize: 12, fontFamily: 'monospace' }}>{record.client_id.length > 24 ? record.client_id.slice(0, 24) + '...' : record.client_id}</Text> },
    { title: t('clients.clientName'), key: 'client_name', render: (_, record) => record.client_name || '-' },
    { title: t('clients.grantTypes'), key: 'grant_types', render: (_, record) => <Space size={[0, 4]} wrap>{(record.grant_types || []).map((g) => <Tag key={g}>{g}</Tag>)}</Space> },
    { title: t('clients.scope'), key: 'scope', render: (_, record) => record.scope || '-' },
    { title: t('clients.redirectUris'), key: 'redirect_uris', render: (_, record) => <div>{(record.redirect_uris || []).map((uri) => <div key={uri} style={{ fontSize: 12, fontFamily: 'monospace' }}>{uri}</div>)}</div> },
    {
      title: t('common.actions'), key: 'actions', width: 160,
      render: (_, record) => (
        <Space size="small">
          <Button size="small" onClick={() => navigate(`/admin/clients/${record.client_id}`)}>{t('common.detail')}</Button>
          <Popconfirm title={`${t('clients.deleteConfirm')}\n${record.client_name || record.client_id}`} onConfirm={() => handleDelete(record.client_id)}>
            <Button size="small" danger>{t('common.delete')}</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <h2 style={{ margin: 0 }}>{t('clients.title')}</h2>
        <Space>
          <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateModalOpen(true)}>{t('clients.createClient')}</Button>
          <Button icon={<ReloadOutlined />} onClick={fetchClients}>{t('common.refresh')}</Button>
        </Space>
      </div>
      <Table columns={columns} dataSource={clients} rowKey="client_id" loading={loading} pagination={false} size="middle" />

      <Modal title={t('clients.createModal.title')} open={createModalOpen} onOk={handleCreate} onCancel={() => { setCreateModalOpen(false); form.resetFields(); }} width={600}>
        <Form form={form} layout="vertical">
          <Form.Item name="client_id" label="Client ID" tooltip={t('clients.createModal.clientIdTip')} rules={[{ pattern: /^[a-z0-9][a-z0-9._-]*$/, message: t('clients.createModal.clientIdPattern') }]}><Input placeholder={t('clients.createModal.clientIdPlaceholder')} style={{ fontFamily: 'monospace' }} /></Form.Item>
          <Form.Item name="client_name" label={t('clients.clientName')} rules={[{ required: true }]}><Input placeholder={t('clients.createModal.namePlaceholder')} /></Form.Item>
          <Form.Item name="client_uri" label={t('clients.clientUri')}><Input placeholder={t('clients.createModal.uriPlaceholder')} /></Form.Item>
          <Form.Item name="redirect_uris" label={t('clients.redirectUrisLabel')}><Input.TextArea rows={3} placeholder={t('clients.createModal.redirectPlaceholder')} style={{ fontFamily: 'monospace' }} /></Form.Item>
          <Form.Item name="grant_types" label={t('clients.grantTypes')} initialValue={['authorization_code', 'refresh_token']}><Select mode="multiple" options={GRANT_TYPES.map((g) => ({ label: g, value: g }))} /></Form.Item>
          <Form.Item name="response_types" label={t('clients.responseTypes')} initialValue={['code']}><Select mode="multiple" options={RESPONSE_TYPES.map((r) => ({ label: r, value: r }))} /></Form.Item>
          <Form.Item name="scope" label={t('clients.scope')} initialValue={['openid', 'profile', 'offline_access']}>
            <Select mode="multiple" placeholder={t('clients.scopePlaceholder')} options={availableScopes.map((s) => ({ label: `${s.name}${s.description ? ' — ' + s.description : ''}`, value: s.name }))} />
          </Form.Item>
          <Form.Item name="token_endpoint_auth_method" label={t('clients.tokenAuthMethod')} initialValue="client_secret_basic"><Select options={TOKEN_AUTH_METHODS.map((m) => ({ label: m, value: m }))} /></Form.Item>
          <Form.Item name="skip_consent" label={t('clients.skipConsent')} valuePropName="checked" extra={t('clients.skipConsentExtra')}>
            <Switch />
          </Form.Item>
          <Form.Item name="skip_logout_consent" label={t('clients.skipLogoutConsent')} valuePropName="checked" extra={t('clients.skipLogoutConsentExtra')}>
            <Switch />
          </Form.Item>
        </Form>
      </Modal>

      <Modal title={t('clients.secretModal.title')} open={!!secretModal} onOk={() => setSecretModal(null)} onCancel={() => setSecretModal(null)} cancelButtonProps={{ style: { display: 'none' } }}>
        <p>{t('clients.secretModal.warning')}</p>
        <p><strong>{t('clients.secretModal.clientId')}</strong></p>
        <Text copyable code>{secretModal?.id}</Text>
        <p style={{ marginTop: 16 }}><strong>{t('clients.secretModal.clientSecret')}</strong></p>
        <Text copyable code>{secretModal?.secret}</Text>
      </Modal>
    </div>
  );
}
