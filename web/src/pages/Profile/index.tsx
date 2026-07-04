import { useCallback } from 'react';
import { Button } from 'antd';
import { ArrowLeftOutlined } from '@ant-design/icons';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { UserProfile } from '../../components/UserProfile';
import { useClientTheme } from '../../hooks/useClientTheme';

export default function ProfilePage() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  useClientTheme();

  // 构建保留 client_id 的导航路径
  const buildNavigatePath = useCallback((basePath: string) => {
    const clientId = searchParams.get('client_id');
    return clientId ? `${basePath}?client_id=${clientId}` : basePath;
  }, [searchParams]);

  return (
    <div className="app-layout">
      <div className="bg-white shadow-sm mb-6">
        <div className="max-w-4xl mx-auto px-6 py-4 flex items-center justify-between">
          <Button icon={<ArrowLeftOutlined />} onClick={() => navigate(buildNavigatePath('/'))}>
            返回
          </Button>
          <h1 className="text-xl font-bold">个人信息</h1>
          <div style={{ width: 80 }}></div>
        </div>
      </div>

      <UserProfile />
    </div>
  );
}
