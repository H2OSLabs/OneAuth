import { useState, useEffect } from 'react';
import { Card, Button, Tag, Typography, Space, App } from 'antd';
import { SafetyCertificateOutlined, CheckCircleFilled, CloseCircleFilled } from '@ant-design/icons';
import { kratosClient } from '../../services/kratos-sdk';
import { initSettingsFlow } from '../../services/kratos';
import TOTPSetup from './TOTPSetup';

const { Text } = Typography;

export default function MFAStatus() {
  // Use context-aware modal/message (Antd 5 + React 19 StrictMode requires this;
  // static Modal.confirm / message.* are unreliable under StrictMode portal teardown).
  const { modal, message } = App.useApp();

  const [hasTOTP, setHasTOTP] = useState(false);
  const [loading, setLoading] = useState(true);
  const [showSetup, setShowSetup] = useState(false);

  const checkTOTPStatus = async () => {
    setLoading(true);
    try {
      const { data: session } = await kratosClient.toSession();
      // Check if TOTP is in authentication methods
      const methods = session.authentication_methods || [];
      const hasTotp = methods.some((m) => m.method === 'totp');
      // Also check AAL level
      const aal = session.authenticator_assurance_level || 'aal1';
      setHasTOTP(hasTotp || aal === 'aal2');
    } catch {
      // If session check fails, assume no TOTP
      setHasTOTP(false);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    checkTOTPStatus();
  }, []);

  const handleDisableTOTP = () => {
    modal.confirm({
      title: 'Disable TOTP',
      content: 'Are you sure you want to disable two-factor authentication? This will reduce your account security.',
      okText: 'Disable',
      okType: 'danger',
      onOk: async () => {
        try {
          // Create settings flow and unlink TOTP
          const flow = await initSettingsFlow();
          await kratosClient.updateSettingsFlow({
            flow: flow.id,
            updateSettingsFlowBody: {
              method: 'totp',
              totp_unlink: true,
            },
          });
          message.success('TOTP has been disabled');
          setHasTOTP(false);
        } catch (e: any) {
          // Surface the underlying error so root cause is visible (was 'Failed to disable TOTP' generic).
          const msg = e?.response?.data?.error?.reason ?? e?.response?.data?.error?.message ?? e?.message ?? 'unknown error';
          message.error('Failed to disable TOTP: ' + msg);
        }
      },
    });
  };

  if (showSetup) {
    return (
      <TOTPSetup
        onComplete={() => {
          setShowSetup(false);
          setHasTOTP(true);
        }}
        onCancel={() => setShowSetup(false)}
      />
    );
  }

  return (
    <Card
      title={
        <Space>
          <SafetyCertificateOutlined />
          <span>Two-Factor Authentication (TOTP)</span>
        </Space>
      }
      loading={loading}
    >
      <Space direction="vertical" style={{ width: '100%' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <Text>Status: </Text>
          {hasTOTP ? (
            <Tag icon={<CheckCircleFilled />} color="success">Enabled</Tag>
          ) : (
            <Tag icon={<CloseCircleFilled />} color="default">Not Enabled</Tag>
          )}
        </div>

        <Text type="secondary">
          {hasTOTP
            ? 'Your account is protected with an authenticator app.'
            : 'Add an extra layer of security by enabling TOTP with an authenticator app.'}
        </Text>

        {hasTOTP ? (
          <Button danger onClick={handleDisableTOTP}>
            Disable TOTP
          </Button>
        ) : (
          <Button type="primary" onClick={() => setShowSetup(true)}>
            Enable TOTP
          </Button>
        )}
      </Space>
    </Card>
  );
}
