import { useState, useEffect } from 'react'
import { useSearchParams } from 'react-router-dom'

/**
 * 显示模式常量
 */
export const DisplayMode = {
  FULL: 'full',     // 全屏模式（默认）
  POPUP: 'popup',   // 弹窗模式（紧凑布局）
} as const

export type DisplayMode = typeof DisplayMode[keyof typeof DisplayMode]

/**
 * 显示模式配置接口
 */
export interface DisplayModeConfig {
  mode: DisplayMode
  isPopup: boolean
  isFull: boolean
  autoClose: boolean  // 登录成功后是否自动关闭
}

/**
 * 检测是否在弹窗中运行
 */
function detectPopupMode(): boolean {
  // 检查 window.opener 是否存在（由 window.open 打开的弹窗）
  if (window.opener && window.opener !== window) {
    return true
  }

  // 检查是否在 iframe 中
  if (window.parent !== window) {
    return true
  }

  return false
}

/**
 * 显示模式 Hook
 *
 * 支持通过 URL 参数控制显示模式：
 * - ?mode=popup    显式设置为弹窗模式
 * - ?mode=full     显式设置为全屏模式
 * - 无参数          自动检测（根据窗口大小判断）
 *
 * @example
 * // 在组件中使用
 * const { mode, isPopup, autoClose } = useDisplayMode()
 *
 * if (isPopup) {
 *   // 应用弹窗布局
 * }
 */
export function useDisplayMode(): DisplayModeConfig {
  const [searchParams] = useSearchParams()
  const [config, setConfig] = useState<DisplayModeConfig>(() => {
    // 1. 优先从 URL 参数获取
    const modeParam = searchParams.get('mode')

    let mode: DisplayMode
    if (modeParam === 'popup' || modeParam === 'full') {
      mode = modeParam
    } else {
      // 2. 自动检测
      mode = detectPopupMode() ? DisplayMode.POPUP : DisplayMode.FULL
    }

    // 3. 检查是否需要自动关闭
    const autoCloseParam = searchParams.get('autoClose')
    const autoClose = autoCloseParam === 'true' || mode === DisplayMode.POPUP

    return {
      mode,
      isPopup: mode === DisplayMode.POPUP,
      isFull: mode === DisplayMode.FULL,
      autoClose,
    }
  })

  useEffect(() => {
    // 监听 URL 参数变化
    const modeParam = searchParams.get('mode')
    if (modeParam && (modeParam === 'popup' || modeParam === 'full')) {
      const autoCloseParam = searchParams.get('autoClose')
      const autoClose = autoCloseParam === 'true' || modeParam === 'popup'

      setConfig({
        mode: modeParam as DisplayMode,
        isPopup: modeParam === 'popup',
        isFull: modeParam === 'full',
        autoClose,
      })
    }
  }, [searchParams])

  // 在弹窗模式下，添加特殊的 CSS class 到 body
  useEffect(() => {
    if (config.isPopup) {
      document.body.classList.add('popup-mode')
      document.body.classList.remove('full-mode')
    } else {
      document.body.classList.add('full-mode')
      document.body.classList.remove('popup-mode')
    }

    return () => {
      document.body.classList.remove('popup-mode', 'full-mode')
    }
  }, [config.isPopup])

  return config
}

/**
 * 通知父窗口
 *
 * 在弹窗模式下，通知父窗口登录成功
 *
 * @param data - 要传递给父窗口的数据
 */
export function notifyParentWindow(data: {
  type: 'login_success' | 'login_error' | 'close'
  payload?: any
}) {
  if (window.opener && window.opener !== window) {
    try {
      window.opener.postMessage(
        {
          source: 'oneauth',
          ...data,
        },
        window.location.origin
      )
    } catch (error) {
      console.error('Failed to notify parent window:', error)
    }
  }
}

/**
 * 关闭弹窗
 *
 * 在弹窗模式下，关闭当前窗口
 */
export function closePopup() {
  if (window.opener && window.opener !== window) {
    notifyParentWindow({ type: 'close' })
    window.close()
  }
}
