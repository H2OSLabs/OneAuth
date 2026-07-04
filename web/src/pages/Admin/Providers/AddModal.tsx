import { useEffect, useMemo, useState } from 'react';
import { Modal, Form, Select, Input, Tooltip, message } from 'antd';
import { InfoCircleOutlined } from '@ant-design/icons';
import {
  listProviderTypes,
  createProvider,
  type OIDCTypeMeta,
  type OIDCTypeListing,
} from '../../../services/admin';
import DynamicForm from './DynamicForm';

interface Props {
  open: boolean;
  onCancel: () => void;
  onSuccess: () => void;
  lang: 'zh' | 'en';
}

export default function AddModal({ open, onCancel, onSuccess, lang }: Props) {
  const [form] = Form.useForm();
  const [types, setTypes] = useState<OIDCTypeListing | null>(null);
  const [selectedType, setSelectedType] = useState<string | null>(null);

  useEffect(() => {
    if (open) {
      listProviderTypes().then(setTypes).catch(() => message.error(lang === 'en' ? 'Failed to load types' : '加载类型失败'));
      setSelectedType(null);
      form.resetFields();
    }
  }, [open, form, lang]);

  const allTypes = useMemo<OIDCTypeMeta[]>(() => {
    if (!types) return [];
    return [...types.native, ...types.custom];
  }, [types]);
  const meta = allTypes.find((t) => t.type === selectedType) ?? null;

  const handleOk = async () => {
    const values = await form.validateFields();
    try {
      const cfg: Record<string, unknown> = {};
      meta?.fields.forEach((f) => {
        if (values[f.name] !== undefined && values[f.name] !== '') {
          cfg[f.name] = values[f.name];
        }
      });
      const result = await createProvider({
        id: values._id,
        type: selectedType!,
        label: values._label,
        client_id: cfg.client_id as string,
        config: cfg,
      });
      message.success(lang === 'en' ? 'Created' : '已创建');
      if (result.hydra_sync_warning) {
        message.warning(result.hydra_sync_warning);
      }
      onSuccess();
    } catch (e: any) {
      message.error((e?.response?.data?.error ?? e.message) || (lang === 'en' ? 'Create failed' : '创建失败'));
    }
  };

  return (
    <Modal
      open={open}
      title={lang === 'en' ? 'Add OIDC Provider' : '新增第三方登录'}
      width={640}
      onCancel={() => { form.resetFields(); setSelectedType(null); onCancel(); }}
      onOk={handleOk}
      okText={lang === 'en' ? 'Create' : '创建'}
      cancelText={lang === 'en' ? 'Cancel' : '取消'}
      destroyOnClose
    >
      <Form form={form} layout="vertical">
        <Form.Item
          label={lang === 'en' ? 'Provider Type' : '类型'}
          required
        >
          <Select
            placeholder={lang === 'en' ? 'Select type…' : '请选择…'}
            value={selectedType ?? undefined}
            onChange={(v) => { setSelectedType(v); form.resetFields(); form.setFieldsValue({ _id: v }); }}
          >
            {types && (
              <>
                <Select.OptGroup label={lang === 'en' ? 'Native (Kratos-supported)' : '原生支持'}>
                  {types.native.map((t) => (
                    <Select.Option key={t.type} value={t.type}>
                      {(lang === 'en' ? t.display_name_en : t.display_name) || t.type}
                      {t.kratos_version && (
                        <Tooltip title={`Kratos ${t.kratos_version} · synced ${t.last_synced_at}`}>
                          {' '}<InfoCircleOutlined style={{ color: '#999' }} />
                        </Tooltip>
                      )}
                    </Select.Option>
                  ))}
                </Select.OptGroup>
                <Select.OptGroup label={lang === 'en' ? 'Custom (self-implemented)' : '自实现'}>
                  {types.custom.map((t) => (
                    <Select.Option key={t.type} value={t.type}>
                      {(lang === 'en' ? t.display_name_en : t.display_name) || t.type}
                    </Select.Option>
                  ))}
                </Select.OptGroup>
              </>
            )}
          </Select>
        </Form.Item>

        {selectedType && meta && (
          <>
            <Form.Item
              label={lang === 'en' ? 'Provider ID' : '实例 ID'}
              name="_id"
              rules={[
                { required: true, message: lang === 'en' ? 'Required' : '必填' },
                { pattern: /^[a-z][a-z0-9-]{0,62}[a-z0-9]$/, message: lang === 'en' ? 'lowercase + digits + hyphen, 2-64 chars' : '小写字母 + 数字 + 连字符,2-64 字符' },
              ]}
              extra={lang === 'en' ? 'Unique within this OneAuth deployment. Use the type name for the default instance, or "type-suffix" for additional instances.' : '在本环境内唯一。默认实例直接用 type 名,多实例用 "type-后缀"'}
            >
              <Input placeholder={selectedType} />
            </Form.Item>
            <Form.Item label={lang === 'en' ? 'Display Label (optional)' : '显示名(可选)'} name="_label">
              <Input />
            </Form.Item>
            <DynamicForm fields={meta.fields} isEdit={false} lang={lang} />
          </>
        )}
      </Form>
    </Modal>
  );
}
