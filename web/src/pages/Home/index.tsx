import { useCallback } from 'react';
import { Button, Card } from 'antd';
import { UserOutlined } from '@ant-design/icons';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { useAuth } from '../../hooks/useAuth';
import { useClientTheme } from '../../hooks/useClientTheme';

export default function HomePage() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { logout } = useAuth();
  useClientTheme();

  // 构建保留 client_id 的导航路径
  const buildNavigatePath = useCallback((basePath: string) => {
    const clientId = searchParams.get('client_id');
    return clientId ? `${basePath}?client_id=${clientId}` : basePath;
  }, [searchParams]);

  return (
    <div className="app-layout">
      <div className="bg-white shadow-sm mb-6">
        <div className="max-w-6xl mx-auto px-6 py-4 flex items-center justify-between">
          <h1 className="text-2xl font-bold">OneAuth 统一登录</h1>
          <div className="space-x-2">
            <Button icon={<UserOutlined />} onClick={() => navigate(buildNavigatePath('/profile'))}>
              个人中心
            </Button>
            <Button onClick={logout}>登出</Button>
          </div>
        </div>
      </div>

      <div className="max-w-6xl mx-auto px-6">
        <Card>
          <div className="text-center py-12">
            <h2 className="text-3xl font-bold mb-4">欢迎使用 OneAuth 统一登录系统</h2>
            <p className="text-gray-600 mb-8">
              基于 React 和 Ory Kratos 的云原生身份认证解决方案
            </p>
            <div className="space-x-4">
              <Button type="primary" size="large" onClick={() => navigate(buildNavigatePath('/profile'))}>
                查看个人信息
              </Button>
              <Button size="large" onClick={() => window.open('https://github.com', '_blank')}>
                查看文档
              </Button>
            </div>
          </div>
        </Card>

        <div className="mt-8 grid grid-cols-1 md:grid-cols-3 gap-6">
          <Card title="多种认证方式" bordered={false}>
            <p className="text-gray-600">
              支持密码、手机验证码、邮箱验证码登录，以及 Google、GitHub 等社交登录
            </p>
          </Card>
          <Card title="云原生架构" bordered={false}>
            <p className="text-gray-600">
              基于 Ory Kratos，提供企业级安全保障、Session Cookie 认证和完善的 Self-Service API
            </p>
          </Card>
          <Card title="灵活集成" bordered={false}>
            <p className="text-gray-600">
              可通过前端嵌入或反向代理集成，支持接入外部 OAuth2/OIDC 提供者（可选配 Hydra 实现 OAuth2 Provider）
            </p>
          </Card>
        </div>

        <div className="mt-8">
          <Card title="🔐 核心特性" bordered={false}>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-gray-700">
              <div>
                <strong>• 完全自定义 UI：</strong>所有认证流程都在自己的前端完成
              </div>
              <div>
                <strong>• Session 管理：</strong>基于 Cookie 的会话机制，无需手动管理 Token
              </div>
              <div>
                <strong>• 多因素认证：</strong>支持邮箱/手机号验证和密码双因素
              </div>
              <div>
                <strong>• 账号恢复：</strong>支持邮箱和手机验证码找回密码
              </div>
              <div>
                <strong>• 社交登录：</strong>可接入任何标准 OAuth2/OIDC 提供者
              </div>
              <div>
                <strong>• 用户管理：</strong>提供完整的 Admin API 用于用户管理
              </div>
            </div>
          </Card>
        </div>
      </div>
    </div>
  );
}
