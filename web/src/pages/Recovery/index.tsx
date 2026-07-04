import { Card } from 'antd';
import { Link, useSearchParams } from 'react-router-dom';
import { RecoveryForm } from '../../components/RecoveryForm';
import { useDisplayMode, closePopup } from '../../hooks/useDisplayMode';
import { useClientTheme } from '../../hooks/useClientTheme';
import { useServerUIConfig } from '../../hooks/useServerUIConfig';
import { useEffect } from 'react';
import { ThemedLoading } from '../../components/ThemedLoading';

export default function RecoveryPage() {
  const { isPopup } = useDisplayMode();
  const [searchParams] = useSearchParams();
  const { config, loading } = useServerUIConfig();

  // 加载客户端主题 CSS
  useClientTheme();

  // Apply basic UI settings
  useEffect(() => {
    if (config?.ui) {
      if (config.ui.title) {
        document.title = `找回密码 - ${config.ui.title}`;
      }
      if (config.ui.theme_color) {
        document.documentElement.style.setProperty('--primary-color', config.ui.theme_color);
      }
    }
  }, [config]);

  // 构造保留查询参数的链接
  const getLinkWithParams = (path: string) => {
    const newParams = new URLSearchParams(searchParams);
    // 确保 mode=popup 存在
    if (isPopup && !newParams.has('mode')) {
      newParams.set('mode', 'popup');
    }
    return `${path}?${newParams.toString()}`;
  };

  const handleClose = () => {
    closePopup();
  };

  if (loading) {
    return <ThemedLoading fullScreen message="加载中..." />;
  }

  const title = config?.ui?.title || 'OneAuth';
  const logoUrl = config?.ui?.logo_url;

  const headerContent = (
    <div className="text-center mb-8">
      {logoUrl ? (
        <img src={logoUrl} alt={title} className="h-12 mx-auto mb-2" />
      ) : (
        <h1 className="auth-title text-3xl font-bold mb-2">找回密码</h1>
      )}
      <p className="auth-subtitle text-gray-500">重置您的账号密码</p>
    </div>
  );

  if (isPopup) {
    return (
      <div
        className="popup-mode-layout auth-layout"
        style={config?.ui?.background_image ? { backgroundImage: `url(${config.ui.background_image})`, backgroundSize: 'cover' } : {}}
      >
        <button
          className="close-button"
          onClick={handleClose}
          aria-label="关闭"
          title="关闭"
        >
          ×
        </button>

        <Card bordered={false} className="auth-content auth-card">
          {headerContent}

          <RecoveryForm />

          <div className="links-container text-center mt-6">
            <span className="text-gray-500">想起密码了? </span>
            <Link to={getLinkWithParams('/login')} className="text-blue-500 hover:underline">返回登录</Link>
          </div>
        </Card>
      </div>
    );
  }

  return (
    <div
      className="auth-layout min-h-screen flex items-center justify-center bg-gray-50 p-4"
      style={config?.ui?.background_image ? { backgroundImage: `url(${config.ui.background_image})`, backgroundSize: 'cover' } : {}}
    >
      <Card className="auth-card w-full max-w-md">
        {headerContent}

        <RecoveryForm />

        <div className="text-center mt-4">
          <span className="text-gray-500">想起密码了? </span>
          <Link to={getLinkWithParams('/login')} className="text-blue-500">返回登录</Link>
        </div>
      </Card>
    </div>
  );
}
