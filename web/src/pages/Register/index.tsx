import { Card } from 'antd';
import { Link, useSearchParams } from 'react-router-dom';
import { RegisterForm } from '../../components/RegisterForm';
import { useDisplayMode, closePopup } from '../../hooks/useDisplayMode';
import { useServerUIConfig } from '../../hooks/useServerUIConfig';
import { useClientTheme } from '../../hooks/useClientTheme';
import { useEffect } from 'react';
import { ThemedLoading } from '../../components/ThemedLoading';

export default function RegisterPage() {
  const { isPopup } = useDisplayMode();
  const [searchParams] = useSearchParams();
  const { config, loading } = useServerUIConfig();

  // 加载客户端主题 CSS
  useClientTheme();

  // Apply basic UI settings
  useEffect(() => {
    if (config?.ui) {
      if (config.ui.title) {
        document.title = config.ui.title;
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
    return <ThemedLoading fullScreen message="加载配置中..." />;
  }

  const title = config?.ui?.title || '用户注册';
  const logoUrl = config?.ui?.logo_url;
  const termsUrl = config?.features?.terms_url;
  const privacyUrl = config?.features?.privacy_url;

  // 法律链接组件
  const legalLinks = (termsUrl || privacyUrl) && (
    <div className="legal-links text-center mt-4 text-sm text-gray-500">
      <span>注册即表示您同意</span>
      {termsUrl && (
        <a href={termsUrl} target="_blank" rel="noopener noreferrer" className="text-blue-500 hover:underline mx-1">
          服务条款
        </a>
      )}
      {termsUrl && privacyUrl && <span>和</span>}
      {privacyUrl && (
        <a href={privacyUrl} target="_blank" rel="noopener noreferrer" className="text-blue-500 hover:underline mx-1">
          隐私政策
        </a>
      )}
    </div>
  );

  const headerContent = (
    <div className="text-center mb-8">
      {logoUrl ? (
        <img src={logoUrl} alt={title} className="h-12 mx-auto mb-2" />
      ) : (
        <h1 className="text-3xl font-bold mb-2">{title}</h1>
      )}
      {!logoUrl && <p className="subtitle">创建您的账号</p>}
    </div>
  );

  if (isPopup) {
    return (
      <div className="popup-mode-layout auth-layout" style={config?.ui?.background_image ? { backgroundImage: `url(${config.ui.background_image})`, backgroundSize: 'cover' } : {}}>
        <button
          className="close-button"
          onClick={handleClose}
          aria-label="关闭"
          title="关闭"
        >
          ×
        </button>

        <Card bordered={false} className="auth-content">
          {headerContent}

          <RegisterForm features={config?.features} />

          <div className="links-container text-center mt-6">
            <span className="text-gray-500">已有账号? </span>
            <Link to={getLinkWithParams('/login')} className="text-blue-500 hover:underline">立即登录</Link>
          </div>
          {legalLinks}
        </Card>
      </div>
    );
  }

  return (
    <div
      className="auth-layout min-h-screen flex items-center justify-center p-4"
      style={config?.ui?.background_image ? { backgroundImage: `url(${config.ui.background_image})`, backgroundSize: 'cover' } : {}}
    >
      <Card className="auth-card w-full max-w-md">
        {headerContent}

        <RegisterForm features={config?.features} />

        <div className="text-center mt-4">
          <span className="text-gray-500">已有账号? </span>
          <Link to={getLinkWithParams('/login')} className="text-blue-500">立即登录</Link>
        </div>
        {legalLinks}
      </Card>
    </div>
  );
}
