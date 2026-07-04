import { useEffect, useState } from 'react';
import { Table, Button, Space, Popconfirm, message, Tag, Modal, Form, Input, Typography } from 'antd';
import { PlusOutlined, ReloadOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { ColumnsType } from 'antd/es/table';
import { listScopes, createScope, updateScope, deleteScope, type ScopeDefinition } from '../../../services/admin';

const { Text } = Typography;

export default function ScopesPage() {
  const { t } = useTranslation();
  const [scopes, setScopes] = useState<ScopeDefinition[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<ScopeDefinition | null>(null);
  const [form] = Form.useForm();

  const fetchScopes = async () => {
    setLoading(true);
    try { setScopes(await listScopes()); }
    catch { message.error(t('scopes.msg.loadFailed')); }
    finally { setLoading(false); }
  };

  useEffect(() => { fetchScopes(); }, []);

  const openCreate = () => { setEditing(null); form.resetFields(); setModalOpen(true); };
  const openEdit = (record: ScopeDefinition) => { setEditing(record); form.setFieldsValue({ name: record.name, description: record.description }); setModalOpen(true); };

  const handleSave = async () => {
    try {
      const values = await form.validateFields();
      if (editing) {
        await updateScope(editing.name, { description: values.description });
        message.success(t('scopes.msg.updated'));
      } else {
        await createScope({ name: values.name.trim(), description: values.description || '' });
        message.success(t('scopes.msg.created'));
      }
      setModalOpen(false); form.resetFields(); setEditing(null); fetchScopes();
    } catch { /* validation */ }
  };

  const handleDelete = async (name: string) => {
    try { await deleteScope(name); message.success(t('scopes.msg.deleted')); fetchScopes(); }
    catch { message.error(t('scopes.msg.deleteFailed')); }
  };

  const columns: ColumnsType<ScopeDefinition> = [
    {
      title: t('scopes.scopeName'), dataIndex: 'name', key: 'name', width: 200,
      render: (name: string, record) => (
        <Space>
          <Text code style={{ fontSize: 13 }}>{name}</Text>
          {record.builtin && <Tag color="blue">{t('scopes.builtin')}</Tag>}
        </Space>
      ),
    },
    { title: t('common.description'), dataIndex: 'description', key: 'description' },
    {
      title: t('common.actions'), key: 'actions', width: 140,
      render: (_, record) => (
        <Space size="small">
          <Button size="small" icon={<EditOutlined />} onClick={() => openEdit(record)}>{t('common.edit')}</Button>
          {!record.builtin && (
            <Popconfirm title={t('scopes.deleteConfirm', { name: record.name })} onConfirm={() => handleDelete(record.name)}>
              <Button size="small" danger icon={<DeleteOutlined />} />
            </Popconfirm>
          )}
        </Space>
      ),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <h2 style={{ margin: 0 }}>{t('scopes.title')}</h2>
        <Space>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>{t('scopes.addScope')}</Button>
          <Button icon={<ReloadOutlined />} onClick={fetchScopes}>{t('common.refresh')}</Button>
        </Space>
      </div>
      <Table columns={columns} dataSource={scopes} rowKey="name" loading={loading} pagination={false} size="middle" />
      <Modal
        title={editing ? t('scopes.modal.editTitle', { name: editing.name }) : t('scopes.modal.addTitle')}
        open={modalOpen}
        onOk={handleSave}
        onCancel={() => { setModalOpen(false); form.resetFields(); setEditing(null); }}
        width={520}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label={t('scopes.scopeName')} rules={[
            { required: true, message: t('scopes.modal.nameRequired') },
            { pattern: /^[a-z][a-z0-9_.:-]*$/, message: t('scopes.modal.namePattern') },
          ]}>
            <Input placeholder={t('scopes.modal.namePlaceholder')} disabled={!!editing} style={{ fontFamily: 'monospace' }} />
          </Form.Item>
          <Form.Item name="description" label={t('common.description')}>
            <Input.TextArea rows={3} placeholder={t('scopes.modal.descPlaceholder')} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
