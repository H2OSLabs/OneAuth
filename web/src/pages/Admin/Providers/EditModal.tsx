import { useEffect, useState } from 'react';
import { Modal, Form, Input, Alert, Spin, message } from 'antd';
import {
  listProviderTypes,
  updateProvider,
  type OIDCProvider,
  type OIDCTypeMeta,
} from '../../../services/admin';
import DynamicForm from './DynamicForm';

interface Props {
  open: boolean;
  provider: OIDCProvider | null;
  onCancel: () => void;
  onSuccess: () => void;
  lang: 'zh' | 'en';
}

export default function EditModal({ open, provider, onCancel, onSuccess, lang }: Props) {
  const [form] = Form.useForm();
  const [meta, setMeta] = useState<OIDCTypeMeta | null>(null);
  const [loadingMeta, setLoadingMeta] = useState(false);
  const [metaError, setMetaError] = useState<string | null>(null);

  useEffect(() => {
    if (!open || !provider) return;
    setLoadingMeta(true);
    setMetaError(null);
    setMeta(null);
    listProviderTypes()
      .then((listing) => {
        const native = listing?.native ?? [];
        const custom = listing?.custom ?? [];
        const m = [...native, ...custom].find((t) => t.type === provider.type) ?? null;
        setMeta(m);
        if (!m) {
          setMetaError(
            lang === 'en'
              ? `No field spec registered for type "${provider.type}". This provider cannot be edited until its type is added to the registry.`
              : `未找到类型 "${provider.type}" 的字段定义,该 provider 暂无法编辑(请确认 registry 已注册此类型)`,
          );
        }
        form.setFieldsValue({
          _label: provider.label ?? '',
          ...provider.config,
        });
      })
      .catch((e: any) => {
        setMetaError(
          (e?.response?.data?.error ?? e?.message) ||
            (lang === 'en' ? 'Failed to load provider types' : '加载 provider 类型失败'),
        );
      })
      .finally(() => setLoadingMeta(false));
  }, [open, provider, form, lang]);

  if (!provider) return null;

  const handleOk = async () => {
    const values = await form.validateFields();
    const cfg: Record<string, unknown> = {};
    meta?.fields.forEach((f) => {
      const v = values[f.name];
      if (v !== undefined && v !== '') cfg[f.name] = v;
    });
    try {
      await updateProvider(provider.id, {
        label: values._label,
        client_id: cfg.client_id as string | undefined,
        config: cfg,
      });
      message.success(lang === 'en' ? 'Saved' : '已保存');
      onSuccess();
    } catch (e: any) {
      message.error((e?.response?.data?.error ?? e.message) || (lang === 'en' ? 'Save failed' : '保存失败'));
    }
  };

  return (
    <Modal
      open={open}
      title={`${lang === 'en' ? 'Edit' : '编辑'} ${provider.label || provider.id}`}
      width={640}
      onCancel={() => { form.resetFields(); onCancel(); }}
      onOk={handleOk}
      okText={lang === 'en' ? 'Save' : '保存'}
      cancelText={lang === 'en' ? 'Cancel' : '取消'}
      destroyOnClose
    >
      {provider.decryption_ok === false && (
        <Alert
          type="error"
          showIcon
          message={lang === 'en' ? 'Key corrupted, please re-set client_secret' : '密钥已损坏,请重新设置 client secret'}
          style={{ marginBottom: 16 }}
        />
      )}
      {metaError && (
        <Alert
          type="error"
          showIcon
          message={metaError}
          style={{ marginBottom: 16 }}
        />
      )}
      <Spin spinning={loadingMeta}>
        <Form form={form} layout="vertical">
          <Form.Item label={lang === 'en' ? 'Display Label' : '显示名'} name="_label">
            <Input />
          </Form.Item>
          {meta && <DynamicForm fields={meta.fields} initialValues={provider.config} isEdit={true} lang={lang} />}
        </Form>
      </Spin>
    </Modal>
  );
}
