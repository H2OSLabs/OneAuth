import { useState, useEffect } from 'react';
import { Card, Tabs, Button, Space, Alert } from 'antd';
import { ArrowLeftOutlined } from '@ant-design/icons';
import { useNavigate, useSearchParams } from 'react-router-dom';
import type { SettingsFlow } from '@ory/kratos-client';
import { initSettingsFlow, getSettingsFlow } from '../../services/kratos';
import { ProfileEditForm } from '../../components/ProfileEditForm';
import { PasswordChangeForm } from '../../components/PasswordChangeForm';
import { EmailChangeForm } from '../../components/EmailChangeForm';
import { PhoneChangeForm } from '../../components/PhoneChangeForm';
import MFAStatus from '../../components/Security/MFAStatus';
import { useClientTheme } from '../../hooks/useClientTheme';
import { ThemedLoading } from '../../components/ThemedLoading';
import './styles.css';

const { TabPane } = Tabs;

export default function SettingsPage() {
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const [flow, setFlow] = useState<SettingsFlow | null>(null);
  const [loading, setLoading] = useState(true);
  useClientTheme();

  // 如果是从 recovery 页面跳转来的，默认显示密码修改页面
  const isFromRecovery = searchParams.get('recovery') === 'true';
  const defaultTab = isFromRecovery ? 'password' : (searchParams.get('tab') || 'profile');
  const [activeTab, setActiveTab] = useState(defaultTab);

  useEffect(() => {
    const init = async () => {
      try {
        setLoading(true);

        // 如果 URL 中带有 flow 参数，说明是从 recovery 跳转来的
        const flowIdFromUrl = searchParams.get('flow');

        if (flowIdFromUrl) {
          // 使用 recovery 成功后创建的 settings flow
          console.log('📥 [Settings] 使用 URL 中的 flow ID:', flowIdFromUrl);
          try {
            const settingsFlow = await getSettingsFlow(flowIdFromUrl);
            setFlow(settingsFlow);
            console.log('✅ [Settings] 成功获取 settings flow:', settingsFlow);
          } catch (error) {
            console.error('获取 settings flow 失败，创建新的:', error);
            // 如果获取失败，创建新的
            const settingsFlow = await initSettingsFlow();
            setFlow(settingsFlow);
          }
        } else {
          // 正常初始化新的 settings flow
          const settingsFlow = await initSettingsFlow();
          setFlow(settingsFlow);
        }
      } catch (error) {
        console.error('初始化设置流程失败:', error);
      } finally {
        setLoading(false);
      }
    };
    init();
  }, [searchParams]);

  const handleFlowUpdate = async () => {
    try {
      const newFlow = await initSettingsFlow();
      setFlow(newFlow);
    } catch (error) {
      console.error('刷新设置流程失败:', error);
    }
  };

  const handleTabChange = (key: string) => {
    setActiveTab(key);
    // 保留 client_id 等重要参数
    const newParams = new URLSearchParams(searchParams);
    newParams.set('tab', key);
    setSearchParams(newParams);
  };

  const handleBack = () => {
    // 保留 client_id 参数
    const clientId = searchParams.get('client_id');
    const profilePath = clientId ? `/profile?client_id=${clientId}` : '/profile';
    navigate(profilePath);
  };

  if (loading || !flow) {
    return <ThemedLoading fullScreen message="加载中..." />;
  }

  return (
    <div className="settings-page app-layout">
      <div className="settings-header">
        <Space>
          <Button
            type="text"
            icon={<ArrowLeftOutlined />}
            onClick={handleBack}
          >
            返回个人中心
          </Button>
        </Space>
        <h1 className="settings-title">账号设置</h1>
      </div>

      <Card className="settings-card">
        {isFromRecovery && (
          <Alert
            message="密码恢复成功"
            description="您的身份已验证成功，请设置新密码。"
            type="success"
            showIcon
            closable
            className="mb-4"
          />
        )}

        <Tabs activeKey={activeTab} onChange={handleTabChange}>
          <TabPane tab="个人信息" key="profile">
            <ProfileEditForm flow={flow} onSuccess={handleFlowUpdate} />
          </TabPane>

          <TabPane tab="修改密码" key="password">
            <PasswordChangeForm flow={flow} onSuccess={handleFlowUpdate} />
          </TabPane>

          <TabPane tab="修改邮箱" key="email">
            <EmailChangeForm flow={flow} onSuccess={handleFlowUpdate} />
          </TabPane>

          <TabPane tab="修改手机" key="phone">
            <PhoneChangeForm flow={flow} onSuccess={handleFlowUpdate} />
          </TabPane>

          <TabPane tab="安全设置" key="security">
            <MFAStatus />
          </TabPane>
        </Tabs>
      </Card>
    </div>
  );
}
