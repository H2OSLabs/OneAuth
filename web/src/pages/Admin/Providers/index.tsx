import { useEffect, useState } from 'react';
import { Card, Row, Col, Button, Switch, message, Tag, Space, Typography, Spin, Popconfirm, Empty } from 'antd';
import { EditOutlined, ReloadOutlined, PlusOutlined, DeleteOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import {
  listProviders,
  toggleProvider,
  deleteProvider,
  type OIDCProvider,
} from '../../../services/admin';
import EditModal from './EditModal';
import AddModal from './AddModal';

const { Text } = Typography;

export default function ProvidersPage() {
  const { i18n } = useTranslation();
  const lang: 'zh' | 'en' = i18n.language?.startsWith('en') ? 'en' : 'zh';
  const [providers, setProviders] = useState<OIDCProvider[]>([]);
  const [loading, setLoading] = useState(false);
  const [editing, setEditing] = useState<OIDCProvider | null>(null);
  const [addOpen, setAddOpen] = useState(false);

  const fetchAll = async () => {
    setLoading(true);
    try {
      setProviders(await listProviders());
    } catch (e: any) {
      message.error('加载失败: ' + (e?.response?.data?.error ?? e.message));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchAll(); }, []);

  const handleToggle = async (p: OIDCProvider) => {
    try {
      await toggleProvider(p.id);
      message.success(p.enabled ? '已停用' : '已启用');
      await fetchAll();
    } catch (e: any) {
      message.error('切换失败: ' + (e?.response?.data?.error ?? e.message));
    }
  };

  const handleDelete = async (p: OIDCProvider) => {
    try {
      await deleteProvider(p.id);
      message.success('已删除');
      await fetchAll();
    } catch (e: any) {
      message.error('删除失败: ' + (e?.response?.data?.error ?? e.message));
    }
  };

  return (
    <div style={{ padding: 24 }}>
      <Space style={{ marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>第三方登录</Typography.Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setAddOpen(true)}>新增</Button>
        <Button icon={<ReloadOutlined />} onClick={fetchAll}>刷新</Button>
      </Space>

      <Spin spinning={loading}>
        {providers.length === 0 ? (
          <Empty description={lang === 'en' ? 'No providers configured. Click "Add" to create one.' : '尚未配置任何 provider,点击"新增"开始'} />
        ) : (
          <Row gutter={[16, 16]}>
            {providers.map((p) => (
              <Col key={p.id} xs={24} sm={12} lg={8}>
                <Card
                  title={
                    <Space>
                      {p.label || p.id}
                      <Tag>{p.type}</Tag>
                      {p.decryption_ok === false && <Tag color="error">密钥损坏</Tag>}
                      {p.decryption_ok !== false && (
                        <Tag color={p.enabled ? 'green' : 'orange'}>
                          {p.enabled ? '已启用' : '已停用'}
                        </Tag>
                      )}
                    </Space>
                  }
                  extra={
                    <Space>
                      {p.decryption_ok !== false && (
                        <Switch checked={p.enabled} onChange={() => handleToggle(p)} />
                      )}
                      <Button icon={<EditOutlined />} onClick={() => setEditing(p)}>编辑</Button>
                      <Popconfirm
                        title={`删除 ${p.id}?`}
                        description={lang === 'en' ? 'This cannot be undone.' : '此操作不可撤销'}
                        onConfirm={() => handleDelete(p)}
                        okText={lang === 'en' ? 'Delete' : '删除'}
                        cancelText={lang === 'en' ? 'Cancel' : '取消'}
                      >
                        <Button danger icon={<DeleteOutlined />} />
                      </Popconfirm>
                    </Space>
                  }
                >
                  <div><Text type="secondary">ID:</Text> <Text code>{p.id}</Text></div>
                  <div style={{ marginTop: 4 }}><Text type="secondary">Client ID:</Text> <Text code>{p.client_id}</Text></div>
                  {p.updated_at && (
                    <div style={{ marginTop: 8, fontSize: 12, color: '#999' }}>
                      最后更新: {new Date(p.updated_at).toLocaleString()} by {p.updated_by || '—'}
                    </div>
                  )}
                </Card>
              </Col>
            ))}
          </Row>
        )}
      </Spin>

      <AddModal open={addOpen} onCancel={() => setAddOpen(false)} onSuccess={() => { setAddOpen(false); fetchAll(); }} lang={lang} />
      <EditModal
        open={!!editing}
        provider={editing}
        onCancel={() => setEditing(null)}
        onSuccess={() => { setEditing(null); fetchAll(); }}
        lang={lang}
      />
    </div>
  );
}
