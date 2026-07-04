import { Card } from 'antd';
import { Link, useSearchParams } from 'react-router-dom';
import { LoginForm } from '../../components/LoginForm';
import { useDisplayMode } from '../../hooks/useDisplayMode';
import PopupLoginLayout from './PopupLayout';
import { useServerUIConfig } from '../../hooks/useServerUIConfig';
import { useClientTheme } from '../../hooks/useClientTheme';
import { useEffect } from 'react';
import { ThemedLoading } from '../../components/ThemedLoading';

export default function LoginPage() {
  const { isPopup } = useDisplayMode();
  const [searchParams] = useSearchParams();
  const { config, loading } = useServerUIConfig();

  // 加载客户端主题 CSS
  useClientTheme();

  // Debug Log
  if (!loading) {
    console.log('🖼️ [LoginPage] Config Loaded:', config);
    console.log('   -> Theme:', config?.theme);
    console.log('   -> Passing Features to LoginForm:', config?.features);
  }

  // Apply basic UI settings
  useEffect(() => {
    if (config?.ui) {
      if (config.ui.title) {
        document.title = config.ui.title;
      }
      if (config.ui.theme_color) {
        // Assuming we use CSS variables for theme color
        document.documentElement.style.setProperty('--primary-color', config.ui.theme_color);
        // Also update Ant Design theme token (if we were using ConfigProvider dynamically,
        // but here we just set a CSS var which might be used by Tailwind or global styles)
      }
    }
  }, [config]);

  // Loading state
  if (loading) {
    return <ThemedLoading fullScreen message="加载配置中..." />;
  }

  // 构造保留查询参数的注册链接
  const registerTo = (() => {
    const params = new URLSearchParams(searchParams);

    // Merge server features into URL params for the Register page
    if (config?.features) {
      if (config.features.register_verify_method) {
        params.set('verify_method', config.features.register_verify_method);
      }
      if (config.features.register_confirm_password !== undefined) {
        params.set('confirm_password', String(config.features.register_confirm_password));
      }
      if (config.features.register_require_username !== undefined) {
        params.set('require_username', String(config.features.register_require_username));
      }
      if (config.features.register_require_name !== undefined) {
        params.set('require_name', String(config.features.register_require_name));
      }
    }

    return `/register?${params.toString()}`;
  })();

  const recoveryTo = `/recovery?${searchParams.toString()}`;

  // 弹窗模式使用专门的布局 (config is now loaded)
  if (isPopup) {
    return <PopupLoginLayout config={config} />;
  }

  const title = config?.ui?.title || 'OneAuth';
  const logoUrl = config?.ui?.logo_url;
  const showRegister = config?.features?.show_register_link !== false; // Default true
  const showRecovery = config?.features?.show_forgot_password_link !== false; // Default true
  const termsUrl = config?.features?.terms_url;
  const privacyUrl = config?.features?.privacy_url;

  // 法律链接组件
  const legalLinks = (termsUrl || privacyUrl) && (
    <div className="legal-links text-center mt-4 text-sm text-gray-500">
      {termsUrl && (
        <a href={termsUrl} target="_blank" rel="noopener noreferrer" className="text-blue-500 hover:underline mx-1">
          服务条款
        </a>
      )}
      {termsUrl && privacyUrl && <span className="text-gray-400">|</span>}
      {privacyUrl && (
        <a href={privacyUrl} target="_blank" rel="noopener noreferrer" className="text-blue-500 hover:underline mx-1">
          隐私政策
        </a>
      )}
    </div>
  );

  // 全屏模式（默认）
  return (
    <div
      className="auth-layout min-h-screen flex items-center justify-center p-4"
      style={config?.ui?.background_image ? { backgroundImage: `url(${config.ui.background_image})`, backgroundSize: 'cover' } : {}}
    >
      <Card className="auth-card w-full max-w-md">
        <div className="text-center mb-6">
          {logoUrl ? (
            <img src={logoUrl} alt={title} className="h-12 mx-auto mb-2" />
          ) : (
            <h1 className="text-3xl font-bold mb-2">{title}</h1>
          )}
          {!logoUrl && <p className="text-gray-500">统一登录平台</p>}
        </div>

        <LoginForm features={config?.features} />

        <div className="text-center mt-4">
          {showRegister && <Link to={registerTo} className="text-blue-500">还没有账号？立即注册</Link>}
          {showRegister && showRecovery && <span className="mx-2 text-gray-400">|</span>}
          {showRecovery && <Link to={recoveryTo} className="text-blue-500">忘记密码？</Link>}
        </div>
        {legalLinks}
      </Card>
    </div>
  );
}
