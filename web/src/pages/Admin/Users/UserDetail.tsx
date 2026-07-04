import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Card, Descriptions, Tag, Button, Space, Spin, message, Modal, Form, Input, Select, Table, Tabs, Typography, Alert, Popconfirm } from 'antd';
import { ArrowLeftOutlined, UnlockOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { normalizePhone } from '../../../utils/validation';
import {
  getIdentity, updateIdentity, listIdentitySessions, setIdentityState, getLockoutStatus, unlockAccount, listRoles,
  adminVerifyAddress, adminSendVerification,
  type KratosIdentity, type KratosSession, type LockoutStatus, type RoleDefinition,
} from '../../../services/admin';

const { Text } = Typography;

export default function UserDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { t } = useTranslation();

  const [identity, setIdentity] = useState<KratosIdentity | null>(null);
  const [sessions, setSessions] = useState<KratosSession[]>([]);
  const [lockout, setLockout] = useState<LockoutStatus | null>(null);
  const [allRoles, setAllRoles] = useState<RoleDefinition[]>([]);
  const [loading, setLoading] = useState(true);
  const [editModalOpen, setEditModalOpen] = useState(false);
  const [metadataModalOpen, setMetadataModalOpen] = useState(false);
  const [rolesModalOpen, setRolesModalOpen] = useState(false);
  const [form] = Form.useForm();
  const [metadataForm] = Form.useForm();
  const [rolesForm] = Form.useForm();

  const fetchIdentity = async () => {
    if (!id) return;
    setLoading(true);
    try {
      const data = await getIdentity(id);
      setIdentity(data);
      const identifier = data.traits.email || data.traits.phone || data.traits.username;
      if (identifier) { try { setLockout(await getLockoutStatus(identifier)); } catch { /* ignore */ } }
    } catch { message.error(t('users.msg.loadFailed')); }
    finally { setLoading(false); }
  };

  const fetchSessions = async () => {
    if (!id) return;
    try { setSessions(await listIdentitySessions(id).then(d => Array.isArray(d) ? d : [])); } catch { setSessions([]); }
  };

  useEffect(() => { fetchIdentity(); fetchSessions(); listRoles().then(setAllRoles).catch(() => {}); }, [id]);

  const handleEditTraits = () => {
    if (!identity) return;
    const name = (identity.traits as Record<string, unknown>).name as Record<string, string> | undefined;
    form.setFieldsValue({
      email: identity.traits.email || '', phone: identity.traits.phone || '',
      username: identity.traits.username || '', display_name: identity.traits.display_name || '',
      first_name: name?.first || '', last_name: name?.last || '',
    });
    setEditModalOpen(true);
  };

  const handleEditMetadata = () => {
    if (!identity) return;
    metadataForm.setFieldsValue({ metadata_public: JSON.stringify(identity.metadata_public || {}, null, 2), metadata_admin: JSON.stringify(identity.metadata_admin || {}, null, 2) });
    setMetadataModalOpen(true);
  };

  const handleEditRoles = () => {
    if (!identity) return;
    const adminMeta = identity.metadata_admin as Record<string, unknown> || {};
    rolesForm.setFieldsValue({ roles: (adminMeta.roles as string[]) || [] });
    setRolesModalOpen(true);
  };

  const [emailVerifyModal, setEmailVerifyModal] = useState<{ traits: Record<string, unknown> } | null>(null);
  const [emailVerifyChoice, setEmailVerifyChoice] = useState<'verified' | 'send' | 'unverified'>('unverified');

  const buildTraitsFromForm = async (): Promise<Record<string, unknown> | null> => {
    try {
      const values = await form.validateFields();
      const traits: Record<string, unknown> = { ...identity!.traits };
      if (values.email) traits.email = values.email; else delete traits.email;
      if (values.phone) traits.phone = normalizePhone(values.phone); else delete traits.phone;
      if (values.username) traits.username = values.username; else delete traits.username;
      if (values.display_name) traits.display_name = values.display_name; else delete traits.display_name;
      const name: Record<string, string> = {};
      if (values.first_name) name.first = values.first_name;
      if (values.last_name) name.last = values.last_name;
      if (Object.keys(name).length > 0) traits.name = name; else delete traits.name;
      return traits;
    } catch { return null; }
  };

  const saveTraitsWithOption = async (traits: Record<string, unknown>, verifyOption?: 'verified' | 'send' | 'unverified') => {
    if (!identity || !id) return;
    try {
      await updateIdentity(id, { schema_id: identity.schema_id, state: identity.state, traits, metadata_public: identity.metadata_public, metadata_admin: identity.metadata_admin });
      // 邮箱验证处理
      if (verifyOption === 'verified' && traits.email) {
        try { await adminVerifyAddress(id, traits.email as string); } catch { /* ignore */ }
      } else if (verifyOption === 'send' && traits.email) {
        try { await adminSendVerification(traits.email as string); } catch { /* ignore */ }
      }
      message.success(t('users.msg.updated')); setEditModalOpen(false); setEmailVerifyModal(null); fetchIdentity();
    } catch { message.error(t('users.msg.updateFailed')); }
  };

  const handleSaveTraits = async () => {
    if (!identity || !id) return;
    const traits = await buildTraitsFromForm();
    if (!traits) return;
    // 检测邮箱是否变更
    const oldEmail = identity.traits.email || '';
    const newEmail = (traits.email as string) || '';
    if (newEmail && newEmail !== oldEmail) {
      setEmailVerifyChoice('unverified');
      setEmailVerifyModal({ traits });
      return;
    }
    await saveTraitsWithOption(traits);
  };

  const handleSaveMetadata = async () => {
    if (!identity || !id) return;
    try {
      const values = await metadataForm.validateFields();
      let metadataPublic: Record<string, unknown>, metadataAdmin: Record<string, unknown>;
      try { metadataPublic = JSON.parse(values.metadata_public || '{}'); metadataAdmin = JSON.parse(values.metadata_admin || '{}'); }
      catch { message.error(t('users.editMetadataModal.invalidJson')); return; }
      await updateIdentity(id, { schema_id: identity.schema_id, state: identity.state, traits: identity.traits, metadata_public: metadataPublic, metadata_admin: metadataAdmin });
      message.success(t('users.msg.updated')); setMetadataModalOpen(false); fetchIdentity();
    } catch { message.error(t('users.msg.updateFailed')); }
  };

  const handleSaveRoles = async () => {
    if (!identity || !id) return;
    try {
      const values = await rolesForm.validateFields();
      const adminMeta = { ...(identity.metadata_admin as Record<string, unknown> || {}) };
      adminMeta.roles = values.roles || [];
      await updateIdentity(id, { schema_id: identity.schema_id, state: identity.state, traits: identity.traits, metadata_public: identity.metadata_public, metadata_admin: adminMeta });
      message.success(t('users.msg.updated')); setRolesModalOpen(false); fetchIdentity();
    } catch { message.error(t('users.msg.updateFailed')); }
  };

  const handleToggleState = async () => {
    if (!identity || !id) return;
    const newState = identity.state === 'active' ? 'inactive' : 'active';
    try { await setIdentityState(id, newState); message.success(newState === 'active' ? t('users.msg.activated') : t('users.msg.deactivated')); fetchIdentity(); }
    catch { message.error(t('users.msg.operationFailed')); }
  };

  const handleUnlock = async () => {
    if (!lockout) return;
    try { await unlockAccount(lockout.identifier); message.success(t('users.msg.unlocked')); setLockout(null); fetchIdentity(); }
    catch { message.error(t('users.msg.unlockFailed')); }
  };

  if (loading) return <Spin size="large" />;
  if (!identity) return <Text>{t('users.notFound')}</Text>;

  const adminMeta = identity.metadata_admin as Record<string, unknown> || {};
  const userRoles = (adminMeta.roles as string[]) || [];

  const sessionColumns = [
    { title: t('users.detail.sessionId'), key: 'id', render: (_: unknown, record: KratosSession) => <Text copyable={{ text: record.id }}>{record.id.slice(0, 12)}...</Text> },
    { title: t('common.active'), key: 'active', render: (_: unknown, record: KratosSession) => <Tag color={record.active ? 'green' : 'red'}>{record.active ? t('common.yes') : t('common.no')}</Tag> },
    { title: t('users.detail.authenticated'), key: 'authenticated_at', render: (_: unknown, record: KratosSession) => new Date(record.authenticated_at).toLocaleString() },
    { title: t('users.detail.expires'), key: 'expires_at', render: (_: unknown, record: KratosSession) => new Date(record.expires_at).toLocaleString() },
    { title: t('users.detail.device'), key: 'device', render: (_: unknown, record: KratosSession) => { const d = record.devices?.[0]; return d ? `${d.ip_address || ''} ${(d.user_agent || '').slice(0, 40)}` : '-'; } },
  ];

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/admin/users')}>{t('common.back')}</Button>
      </Space>

      {lockout?.locked && (
        <Alert type="error" showIcon style={{ marginBottom: 16 }} message={
          <Space>
            {t('users.detail.lockedAlert', { time: new Date(lockout.locked_until!).toLocaleString(), count: lockout.failures })}
            <Popconfirm title={t('lockout.unlockThisAccount')} onConfirm={handleUnlock}>
              <Button size="small" type="primary" icon={<UnlockOutlined />}>{t('common.unlock')}</Button>
            </Popconfirm>
          </Space>
        } />
      )}

      <Tabs items={[
        {
          key: 'info', label: t('users.detail.basicInfo'),
          children: (
            <Card title={t('users.detail.userDetails')} extra={
              <Space>
                <Button onClick={handleEditTraits}>{t('users.detail.editTraits')}</Button>
                <Button onClick={handleEditRoles}>{t('users.detail.assignRoles')}</Button>
                <Button onClick={handleEditMetadata}>{t('users.detail.editMetadata')}</Button>
                <Button danger={identity.state === 'active'} onClick={handleToggleState}>
                  {identity.state === 'active' ? t('users.deactivate') : t('users.activate')}
                </Button>
              </Space>
            }>
              <Descriptions column={2} bordered size="small">
                <Descriptions.Item label={t('users.detail.id')} span={2}><Text copyable>{identity.id}</Text></Descriptions.Item>
                <Descriptions.Item label={t('users.state')}><Tag color={identity.state === 'active' ? 'green' : 'red'}>{identity.state === 'active' ? t('common.active') : t('common.inactive')}</Tag></Descriptions.Item>
                <Descriptions.Item label={t('users.detail.schema')}>{identity.schema_id}</Descriptions.Item>
                <Descriptions.Item label={t('users.email')}>{identity.traits.email || '-'}</Descriptions.Item>
                <Descriptions.Item label={t('users.phone')}>{identity.traits.phone || '-'}</Descriptions.Item>
                <Descriptions.Item label={t('users.detail.username')}>{identity.traits.username || '-'}</Descriptions.Item>
                <Descriptions.Item label={t('users.detail.displayName')}>{identity.traits.display_name || '-'}</Descriptions.Item>
                <Descriptions.Item label={t('users.detail.roles')} span={2}>
                  {userRoles.length > 0 ? userRoles.map((r) => { const rd = allRoles.find((d) => d.key === r); return <Tag key={r} color="blue">{rd ? rd.name : r}</Tag>; }) : <Text type="secondary">{t('users.detail.noRoles')}</Text>}
                  {Boolean(adminMeta.is_superadmin) && <Tag color="red">{t('users.detail.superadmin')}</Tag>}
                </Descriptions.Item>
                <Descriptions.Item label={t('users.created')}>{new Date(identity.created_at).toLocaleString()}</Descriptions.Item>
                <Descriptions.Item label={t('users.updated')}>{new Date(identity.updated_at).toLocaleString()}</Descriptions.Item>
              </Descriptions>
              {identity.verifiable_addresses && identity.verifiable_addresses.length > 0 && (
                <div style={{ marginTop: 24 }}>
                  <h4>{t('users.detail.verifiableAddresses')}</h4>
                  {identity.verifiable_addresses.map((addr) => (
                    <div key={addr.id} style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 8 }}>
                      <Tag color={addr.verified ? 'green' : 'orange'}>
                        {addr.via}: {addr.value} ({addr.verified ? t('users.detail.verified') : t('users.detail.unverified')})
                      </Tag>
                      {!addr.verified && (
                        <Space size="small">
                          <Popconfirm title={t('users.detail.confirmVerify')} onConfirm={async () => {
                            try { await adminVerifyAddress(id!, addr.value); message.success(t('users.detail.verifySuccess')); fetchIdentity(); }
                            catch { message.error(t('users.msg.operationFailed')); }
                          }}>
                            <Button size="small" type="link">{t('users.detail.markVerified')}</Button>
                          </Popconfirm>
                          <Button size="small" type="link" onClick={async () => {
                            try { await adminSendVerification(addr.value); message.success(t('users.detail.verificationSent')); }
                            catch { message.error(t('users.msg.operationFailed')); }
                          }}>{t('users.detail.sendVerification')}</Button>
                        </Space>
                      )}
                    </div>
                  ))}
                </div>
              )}
              {(identity.metadata_public || identity.metadata_admin) && (
                <div style={{ marginTop: 24 }}>
                  <h4>{t('users.detail.metadata')}</h4>
                  {identity.metadata_public && Object.keys(identity.metadata_public).length > 0 && (
                    <div style={{ marginBottom: 8 }}><Text type="secondary">{t('users.detail.public')}</Text><Text code>{JSON.stringify(identity.metadata_public)}</Text></div>
                  )}
                  {identity.metadata_admin && Object.keys(identity.metadata_admin).length > 0 && (
                    <div><Text type="secondary">{t('users.detail.adminMeta')}</Text><Text code>{JSON.stringify(identity.metadata_admin)}</Text></div>
                  )}
                </div>
              )}
            </Card>
          ),
        },
        {
          key: 'sessions', label: t('users.detail.sessions', { count: sessions.length }),
          children: <Table columns={sessionColumns} dataSource={sessions} rowKey="id" size="small" pagination={false} />,
        },
      ]} />

      <Modal title={t('users.editTraitsModal.title')} open={editModalOpen} onOk={handleSaveTraits} onCancel={() => setEditModalOpen(false)}>
        <Form form={form} layout="vertical">
          <Form.Item name="email" label={t('users.email')}><Input /></Form.Item>
          <Form.Item name="phone" label={t('users.phone')} extra={t('users.editTraitsModal.phoneExtra')}><Input placeholder={t('users.editTraitsModal.phonePlaceholder')} /></Form.Item>
          <Form.Item name="username" label={t('users.detail.username')} rules={[
            { min: 3, message: t('users.editTraitsModal.usernameMin') },
            { max: 30, message: t('users.editTraitsModal.usernameMax') },
            { pattern: /^[a-zA-Z0-9._-]*$/, message: t('users.editTraitsModal.usernamePattern') },
          ]}><Input /></Form.Item>
          <Form.Item name="display_name" label={t('users.detail.displayName')}><Input /></Form.Item>
          <div style={{ display: 'flex', gap: 12 }}>
            <Form.Item name="last_name" label={t('users.detail.lastName')} style={{ flex: 1 }}><Input /></Form.Item>
            <Form.Item name="first_name" label={t('users.detail.firstName')} style={{ flex: 1 }}><Input /></Form.Item>
          </div>
        </Form>
      </Modal>

      <Modal title={t('users.emailVerifyModal.title')} open={!!emailVerifyModal} onOk={() => emailVerifyModal && saveTraitsWithOption(emailVerifyModal.traits, emailVerifyChoice)} onCancel={() => setEmailVerifyModal(null)}>
        <p>{t('users.emailVerifyModal.description')}</p>
        <Select style={{ width: '100%' }} value={emailVerifyChoice} onChange={setEmailVerifyChoice} options={[
          { label: t('users.emailVerifyModal.markVerified'), value: 'verified' },
          { label: t('users.emailVerifyModal.sendVerification'), value: 'send' },
          { label: t('users.emailVerifyModal.saveUnverified'), value: 'unverified' },
        ]} />
      </Modal>

      <Modal title={t('users.editMetadataModal.title')} open={metadataModalOpen} onOk={handleSaveMetadata} onCancel={() => setMetadataModalOpen(false)} width={600}>
        <Form form={metadataForm} layout="vertical">
          <Form.Item name="metadata_public" label={t('users.editMetadataModal.publicMeta')}><Input.TextArea rows={6} style={{ fontFamily: 'monospace' }} /></Form.Item>
          <Form.Item name="metadata_admin" label={t('users.editMetadataModal.adminMeta')}><Input.TextArea rows={6} style={{ fontFamily: 'monospace' }} /></Form.Item>
        </Form>
      </Modal>

      <Modal title={t('users.assignRolesModal.title')} open={rolesModalOpen} onOk={handleSaveRoles} onCancel={() => setRolesModalOpen(false)}>
        <Form form={rolesForm} layout="vertical">
          <Form.Item name="roles" label={t('users.assignRolesModal.rolesLabel')} extra={t('users.assignRolesModal.rolesExtra')}>
            <Select mode="multiple" placeholder={t('users.assignRolesModal.rolesPlaceholder')} options={allRoles.map((r) => ({ label: `${r.name} — ${r.description}`, value: r.key }))} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
