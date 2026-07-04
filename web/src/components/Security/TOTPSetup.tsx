import { useState } from 'react';
import { Button, Input, Steps, Alert, Typography, Space, Card, message } from 'antd';
import { SafetyCertificateOutlined, QrcodeOutlined, CheckCircleOutlined } from '@ant-design/icons';
import { initSettingsFlow } from '../../services/kratos';
import { kratosClient } from '../../services/kratos-sdk';
import type { UiNode, UiNodeImageAttributes, UiNodeTextAttributes } from '@ory/kratos-client';

const { Text, Paragraph } = Typography;

interface TOTPSetupProps {
  onComplete: () => void;
  onCancel: () => void;
}

export default function TOTPSetup({ onComplete, onCancel }: TOTPSetupProps) {
  const [step, setStep] = useState(0);
  const [flowId, setFlowId] = useState('');
  const [qrCode, setQrCode] = useState('');
  const [secretKey, setSecretKey] = useState('');
  const [totpCode, setTotpCode] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Step 1: Initialize TOTP settings flow
  const initFlow = async () => {
    setLoading(true);
    setError('');
    try {
      const flow = await initSettingsFlow();
      setFlowId(flow.id);

      // Look for TOTP nodes in the flow
      const allNodes = flow.ui?.nodes || [];
      const totpNodes = allNodes.filter(
        (n: UiNode) => n.group === 'totp'
      );

      // Find QR code image node
      const qrNode = totpNodes.find(
        (n: UiNode) => n.type === 'img'
      );
      if (qrNode) {
        const imgAttrs = qrNode.attributes as UiNodeImageAttributes;
        if (imgAttrs.src) {
          setQrCode(imgAttrs.src);
        }
      }

      // Find secret key text node
      const secretNode = totpNodes.find(
        (n: UiNode) => n.type === 'text'
      );
      if (secretNode) {
        const textAttrs = secretNode.attributes as UiNodeTextAttributes;
        if (textAttrs.text?.text) {
          setSecretKey(textAttrs.text.text);
        }
      }

      setStep(1);
    } catch (err) {
      console.error('Failed to init TOTP flow:', err);
      setError('Failed to initialize TOTP setup. Please try again.');
    } finally {
      setLoading(false);
    }
  };

  // Step 2: Verify TOTP code
  const verifyCode = async () => {
    if (totpCode.length !== 6) {
      setError('Please enter a 6-digit code');
      return;
    }

    setLoading(true);
    setError('');
    try {
      await kratosClient.updateSettingsFlow({
        flow: flowId,
        updateSettingsFlowBody: {
          method: 'totp',
          totp_code: totpCode,
        },
      });

      message.success('TOTP has been enabled successfully!');
      setStep(2);
    } catch (err: unknown) {
      const axiosErr = err as { response?: { data?: { ui?: { messages?: Array<{ text?: string }> } } } };
      const msgs = axiosErr?.response?.data?.ui?.messages;
      if (msgs?.length) {
        setError(msgs.map((m) => m.text).join('; '));
      } else {
        setError('Verification failed. Please check your code and try again.');
      }
    } finally {
      setLoading(false);
    }
  };

  return (
    <Card style={{ maxWidth: 500 }}>
      <Steps
        current={step}
        size="small"
        style={{ marginBottom: 24 }}
        items={[
          { title: 'Start', icon: <SafetyCertificateOutlined /> },
          { title: 'Scan QR', icon: <QrcodeOutlined /> },
          { title: 'Done', icon: <CheckCircleOutlined /> },
        ]}
      />

      {error && <Alert type="error" message={error} showIcon style={{ marginBottom: 16 }} />}

      {step === 0 && (
        <div>
          <Paragraph>
            Two-factor authentication (2FA) adds an extra layer of security. You will need an
            authenticator app like Google Authenticator or Microsoft Authenticator.
          </Paragraph>
          <Space>
            <Button type="primary" onClick={initFlow} loading={loading}>
              Begin Setup
            </Button>
            <Button onClick={onCancel}>Cancel</Button>
          </Space>
        </div>
      )}

      {step === 1 && (
        <div>
          <Paragraph>Scan this QR code with your authenticator app:</Paragraph>
          {qrCode && (
            <div style={{ textAlign: 'center', marginBottom: 16 }}>
              <img src={qrCode} alt="TOTP QR Code" style={{ maxWidth: 200 }} />
            </div>
          )}
          {secretKey && (
            <Paragraph>
              <Text type="secondary">Manual entry key: </Text>
              <Text code copyable>{secretKey}</Text>
            </Paragraph>
          )}
          <Paragraph>Enter the 6-digit code from your authenticator app:</Paragraph>
          <Space>
            <Input
              value={totpCode}
              onChange={(e) => setTotpCode(e.target.value.replace(/\D/g, '').slice(0, 6))}
              placeholder="000000"
              maxLength={6}
              style={{ width: 120, fontSize: 18, textAlign: 'center', letterSpacing: 4 }}
              onPressEnter={verifyCode}
            />
            <Button type="primary" onClick={verifyCode} loading={loading} disabled={totpCode.length !== 6}>
              Verify
            </Button>
          </Space>
        </div>
      )}

      {step === 2 && (
        <div>
          <Alert
            type="success"
            message="TOTP Enabled"
            description="Two-factor authentication has been successfully enabled for your account."
            showIcon
            style={{ marginBottom: 16 }}
          />
          <Button type="primary" onClick={onComplete}>
            Done
          </Button>
        </div>
      )}
    </Card>
  );
}
