import { Card } from 'antd'
import { Link, useSearchParams } from 'react-router-dom'
import { LoginForm } from '../../components/LoginForm'
import { useDisplayMode, closePopup } from '../../hooks/useDisplayMode'
import type { ClientUIConfig } from '../../types/ui-config'

interface PopupLoginLayoutProps {
  config?: ClientUIConfig | null;
}

/**
 * 弹窗模式登录页面布局
 * 
 * 适配 Figma 设计风格
 */
export default function PopupLoginLayout({ config }: PopupLoginLayoutProps) {
  const { isPopup } = useDisplayMode()
  const [searchParams] = useSearchParams()

  const handleClose = () => {
    closePopup()
  }

  // 构造保留查询参数的链接
  const getLinkWithParams = (path: string) => {
    const newParams = new URLSearchParams(searchParams)
    // 确保 mode=popup 存在
    if (!newParams.has('mode')) {
      newParams.set('mode', 'popup')
    }

    // Merge server features into URL params if registering
    if (path === '/register' && config?.features) {
      if (config.features.register_verify_method) {
        newParams.set('verify_method', config.features.register_verify_method);
      }
      if (config.features.register_confirm_password !== undefined) {
        newParams.set('confirm_password', String(config.features.register_confirm_password));
      }
      if (config.features.register_require_username !== undefined) {
        newParams.set('require_username', String(config.features.register_require_username));
      }
      if (config.features.register_require_name !== undefined) {
        newParams.set('require_name', String(config.features.register_require_name));
      }
    }

    return `${path}?${newParams.toString()}`
  }

  const title = config?.ui?.title || 'OneAuth';
  const logoUrl = config?.ui?.logo_url;
  const showRegister = config?.features?.show_register_link !== false;
  const showRecovery = config?.features?.show_forgot_password_link !== false;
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

  return (
    <div className="popup-mode-layout auth-layout" style={config?.ui?.background_image ? { backgroundImage: `url(${config.ui.background_image})`, backgroundSize: 'cover' } : {}}>
      {/* 关闭按钮 */}
      {isPopup && (
        <button
          className="close-button"
          onClick={handleClose}
          aria-label="关闭"
          title="关闭"
        >
          ×
        </button>
      )}

      {/* 内容容器 */}
      <Card bordered={false} className="auth-content">
        <div className="text-center mb-8">
          {logoUrl ? (
            <img src={logoUrl} alt={title} className="h-12 mx-auto mb-2" />
          ) : (
            <h1 className="text-3xl font-bold mb-2">{title}</h1>
          )}
          {!logoUrl && <p className="subtitle">统一登录平台</p>}
        </div>

        <LoginForm features={config?.features} />

        <div className="links-container text-center mt-6">
          {showRegister && (
            <Link to={getLinkWithParams('/register')} className="text-blue-500 hover:underline">
              还没有账号？立即注册
            </Link>
          )}
          {showRegister && showRecovery && <span className="mx-3 text-gray-300">|</span>}
          {showRecovery && (
            <Link to={getLinkWithParams('/recovery')} className="text-blue-500 hover:underline">
              忘记密码？
            </Link>
          )}
        </div>
        {legalLinks}
      </Card>
    </div>
  )
}
