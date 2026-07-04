import { Form, Input, Select } from 'antd';
import type { OIDCFieldSpec } from '../../../services/admin';

interface Props {
  fields: OIDCFieldSpec[];
  /** values for edit mode (sensitive shown as masked from API; user types new to override) */
  initialValues?: Record<string, unknown>;
  /** when true, sensitive fields are optional (empty = keep existing) */
  isEdit: boolean;
  /** UI language ('zh' | 'en') — picks Label vs LabelEN, Help vs HelpEN */
  lang: 'zh' | 'en';
}

export default function DynamicForm({ fields, initialValues, isEdit, lang }: Props) {
  const label = (f: OIDCFieldSpec) => (lang === 'en' ? f.label_en || f.label : f.label);
  const help = (f: OIDCFieldSpec) => (lang === 'en' ? f.help_en : f.help);

  return (
    <>
      {fields.map((f) => {
        const required = f.required && !(isEdit && f.sensitive); // sensitive on edit: optional
        const rules: any[] = [];
        if (required) rules.push({ required: true, message: lang === 'en' ? 'Required' : '必填' });
        if (f.validation) rules.push({ pattern: new RegExp(f.validation), message: 'Invalid format' });

        const placeholder =
          isEdit && f.sensitive
            ? lang === 'en'
              ? 'Leave empty to keep current'
              : '留空表示不修改'
            : (f.default as string) || '';

        return (
          <Form.Item
            key={f.name}
            label={label(f)}
            name={f.name}
            rules={rules}
            extra={help(f)}
            initialValue={isEdit && f.sensitive ? '' : (initialValues?.[f.name] ?? f.default)}
          >
            {renderInput(f, placeholder)}
          </Form.Item>
        );
      })}
    </>
  );
}

function renderInput(f: OIDCFieldSpec, placeholder: string) {
  switch (f.type) {
    case 'secret':
      return <Input.Password placeholder={placeholder} autoComplete="new-password" />;
    case 'textarea':
      return <Input.TextArea rows={6} placeholder={placeholder} />;
    case 'select':
      return (
        <Select placeholder={placeholder}>
          {(f.options ?? []).map((opt) => (
            <Select.Option key={opt} value={opt}>
              {opt}
            </Select.Option>
          ))}
        </Select>
      );
    case 'url':
      return <Input type="url" placeholder={placeholder} />;
    default:
      return <Input placeholder={placeholder} />;
  }
}
