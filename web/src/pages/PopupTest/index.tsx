import { useState } from 'react'
import { Button, Card, message, Alert, Space, Divider } from 'antd'
import {
  LoginOutlined,
  WindowsOutlined,
  FullscreenOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined
} from '@ant-design/icons'

/**
 * 弹窗登录测试页面
 *
 * 用于测试 OneAuth 弹窗模式登录功能
 */
export default function PopupTestPage() {
  const [loading, setLoading] = useState(false)
  const [popupWindow, setPopupWindow] = useState<Window | null>(null)
  const [loginResult, setLoginResult] = useState<string>('')

  /**
   * 测试弹窗登录 - 自动检测模式
   */
  const testPopupLogin = () => {
    setLoading(true)
    setLoginResult('')

    try {
      // 打开弹窗（不带参数，自动检测）
      const popup = window.open(
        'http://localhost:8081/login',
        'OneAuth Login',
        'width=900,height=648,left=400,top=200,toolbar=no,menubar=no,location=yes,status=no,scrollbars=yes,resizable=yes'
      )

      if (!popup) {
        message.error('弹窗被浏览器拦截，请允许弹窗后重试')
        setLoading(false)
        return
      }

      setPopupWindow(popup)
      message.success('弹窗已打开（自动检测模式）')

      // 监听弹窗关闭
      const checkInterval = setInterval(() => {
        if (popup.closed) {
          clearInterval(checkInterval)
          setLoading(false)
          setPopupWindow(null)
          setLoginResult('弹窗已关闭')
          message.info('弹窗已关闭')
        }
      }, 500)

      // 30秒超时
      setTimeout(() => {
        if (!popup.closed) {
          clearInterval(checkInterval)
          popup.close()
          setLoading(false)
          setPopupWindow(null)
          setLoginResult('超时自动关闭')
        }
      }, 30000)

    } catch (error) {
      console.error('打开弹窗失败:', error)
      message.error('打开弹窗失败')
      setLoading(false)
    }
  }

  /**
   * 测试弹窗登录 - 显式指定 popup 模式
   */
  const testPopupLoginExplicit = () => {
    setLoading(true)
    setLoginResult('')

    try {
      // 打开弹窗（带 mode=popup 参数）
      const popup = window.open(
        'http://localhost:8081/login?mode=popup',
        'OneAuth Login',
        'width=500,height=600,left=400,top=200,toolbar=no,menubar=no,location=yes,status=no,scrollbars=yes,resizable=yes'
      )

      if (!popup) {
        message.error('弹窗被浏览器拦截，请允许弹窗后重试')
        setLoading(false)
        return
      }

      setPopupWindow(popup)
      message.success('弹窗已打开（显式 popup 模式）')

      // 监听弹窗关闭
      const checkInterval = setInterval(() => {
        if (popup.closed) {
          clearInterval(checkInterval)
          setLoading(false)
          setPopupWindow(null)
          setLoginResult('弹窗已关闭')
          message.info('弹窗已关闭')
        }
      }, 500)

      // 30秒超时
      setTimeout(() => {
        if (!popup.closed) {
          clearInterval(checkInterval)
          popup.close()
          setLoading(false)
          setPopupWindow(null)
          setLoginResult('超时自动关闭')
        }
      }, 30000)

    } catch (error) {
      console.error('打开弹窗失败:', error)
      message.error('打开弹窗失败')
      setLoading(false)
    }
  }

  /**
   * 测试全屏模式
   */
  const testFullscreenLogin = () => {
    window.open(
      `${window.location.origin}/login?mode=full`,
      'OneAuth Login Fullscreen',
      'width=1024,height=768'
    )
    message.info('全屏模式已在新窗口打开')
  }

  /**
   * 测试页面跳转
   */
  const testRedirectLogin = () => {
    window.location.href = 'http://localhost:8081/login'
  }

  /**
   * 关闭当前弹窗
   */
  const closePopup = () => {
    if (popupWindow && !popupWindow.closed) {
      popupWindow.close()
      setPopupWindow(null)
      setLoading(false)
      message.info('已手动关闭弹窗')
    }
  }

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="max-w-4xl mx-auto">
        {/* 标题 */}
        <div className="text-center mb-8">
          <h1 className="text-4xl font-bold mb-2">OneAuth 弹窗登录测试</h1>
          <p className="text-gray-600">测试不同的登录模式和参数配置</p>
        </div>

        {/* 说明 */}
        <Alert
          message="测试说明"
          description={
            <div>
              <p>1. 点击下方按钮测试不同的登录模式</p>
              <p>2. 弹窗模式会在 500x600 的小窗口中打开登录页</p>
              <p>3. 登录成功后弹窗会自动关闭（如果配置了自动关闭）</p>
              <p>4. 请确保 OneAuth 服务正在运行（http://localhost:8081）</p>
            </div>
          }
          type="info"
          showIcon
          className="mb-6"
        />

        {/* 测试按钮 */}
        <Card title="🧪 测试登录模式" className="mb-6">
          <Space direction="vertical" size="large" style={{ width: '100%' }}>
            {/* 弹窗模式 - 自动检测 */}
            <div>
              <h3 className="text-lg font-semibold mb-2">
                <WindowsOutlined className="mr-2" />
                弹窗模式 - 自动检测
              </h3>
              <p className="text-gray-600 mb-3">
                不带参数，由 OneAuth 自动检测窗口环境
              </p>
              <Button
                type="primary"
                size="large"
                icon={<LoginOutlined />}
                onClick={testPopupLogin}
                loading={loading}
                disabled={!!popupWindow}
              >
                测试弹窗登录（自动检测）
              </Button>
            </div>

            <Divider />

            {/* 弹窗模式 - 显式指定 */}
            <div>
              <h3 className="text-lg font-semibold mb-2">
                <WindowsOutlined className="mr-2" />
                弹窗模式 - 显式指定 <code className="text-sm bg-gray-100 px-2 py-1 rounded">?mode=popup</code>
              </h3>
              <p className="text-gray-600 mb-3">
                带 mode=popup 参数，强制使用弹窗布局
              </p>
              <Button
                type="primary"
                size="large"
                icon={<LoginOutlined />}
                onClick={testPopupLoginExplicit}
                loading={loading}
                disabled={!!popupWindow}
              >
                测试弹窗登录（显式指定）
              </Button>
            </div>

            <Divider />

            {/* 全屏模式 */}
            <div>
              <h3 className="text-lg font-semibold mb-2">
                <FullscreenOutlined className="mr-2" />
                全屏模式 <code className="text-sm bg-gray-100 px-2 py-1 rounded">?mode=full</code>
              </h3>
              <p className="text-gray-600 mb-3">
                在大窗口中打开，使用标准布局
              </p>
              <Button
                size="large"
                icon={<LoginOutlined />}
                onClick={testFullscreenLogin}
              >
                测试全屏模式
              </Button>
            </div>

            <Divider />

            {/* 页面跳转 */}
            <div>
              <h3 className="text-lg font-semibold mb-2">
                <LoginOutlined className="mr-2" />
                页面跳转
              </h3>
              <p className="text-gray-600 mb-3">
                直接跳转到登录页（非弹窗）
              </p>
              <Button
                size="large"
                icon={<LoginOutlined />}
                onClick={testRedirectLogin}
              >
                跳转到登录页
              </Button>
            </div>
          </Space>

          {/* 弹窗控制 */}
          {popupWindow && (
            <div className="mt-6 p-4 bg-blue-50 rounded">
              <p className="text-blue-800 mb-2">
                <CheckCircleOutlined className="mr-2" />
                弹窗已打开，正在监听...
              </p>
              <Button
                danger
                icon={<CloseCircleOutlined />}
                onClick={closePopup}
              >
                手动关闭弹窗
              </Button>
            </div>
          )}

          {/* 登录结果 */}
          {loginResult && (
            <div className="mt-4 p-4 bg-green-50 rounded">
              <p className="text-green-800">
                <CheckCircleOutlined className="mr-2" />
                {loginResult}
              </p>
            </div>
          )}
        </Card>

        {/* 参数说明 */}
        <Card title="📋 参数说明">
          <div className="space-y-4">
            <div>
              <h4 className="font-semibold mb-1">无参数（自动检测）</h4>
              <code className="text-sm bg-gray-100 px-2 py-1 rounded">
                http://localhost:8081/login
              </code>
              <p className="text-gray-600 text-sm mt-1">
                OneAuth 会检测 window.opener 和窗口尺寸，自动判断是否使用弹窗模式
              </p>
            </div>

            <div>
              <h4 className="font-semibold mb-1">弹窗模式</h4>
              <code className="text-sm bg-gray-100 px-2 py-1 rounded">
                http://localhost:8081/login?mode=popup
              </code>
              <p className="text-gray-600 text-sm mt-1">
                强制使用弹窗布局，适合 900x648 的小窗口
              </p>
            </div>

            <div>
              <h4 className="font-semibold mb-1">全屏模式</h4>
              <code className="text-sm bg-gray-100 px-2 py-1 rounded">
                http://localhost:8081/login?mode=full
              </code>
              <p className="text-gray-600 text-sm mt-1">
                强制使用全屏布局，标准的登录页面
              </p>
            </div>

            <div>
              <h4 className="font-semibold mb-1">禁用自动关闭</h4>
              <code className="text-sm bg-gray-100 px-2 py-1 rounded">
                {window.location.origin}/login?mode=popup&autoClose=false
              </code>
              <p className="text-gray-600 text-sm mt-1">
                登录成功后不自动关闭弹窗（需要手动关闭）
              </p>
            </div>
          </div>
        </Card>

        {/* 技术说明 */}
        <Card title="🔧 技术说明" className="mt-6">
          <div className="space-y-2 text-sm text-gray-700">
            <p><strong>弹窗尺寸:</strong> 500 x 600 像素</p>
            <p><strong>弹窗位置:</strong> 屏幕居中（left=400, top=200）</p>
            <p><strong>自动检测条件:</strong></p>
            <ul className="list-disc list-inside ml-4">
              <li>检测到 window.opener 存在</li>
              <li>或窗口宽度 &lt; 1000px</li>
              <li>或窗口高度 &lt; 800px</li>
            </ul>
            <p><strong>弹窗特性:</strong></p>
            <ul className="list-disc list-inside ml-4">
              <li>紧凑的布局设计</li>
              <li>登录成功后自动关闭</li>
              <li>通过 postMessage 通知父窗口</li>
              <li>30秒自动超时保护</li>
            </ul>
          </div>
        </Card>

        {/* 快速链接 */}
        <div className="mt-6 text-center text-sm text-gray-600">
          <p>
            查看文档: {' '}
            <a
              href="/docs/POPUP_MODE_QUICKSTART.md"
              className="text-blue-500 hover:text-blue-700"
              target="_blank"
            >
              弹窗模式快速指南
            </a>
          </p>
        </div>
      </div>
    </div>
  )
}
