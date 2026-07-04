import { useEffect, useRef } from 'react';
import { useServerUIConfig } from './useServerUIConfig';

/**
 * 客户端主题加载 Hook
 *
 * 根据服务端返回的 UI 配置中的 theme 字段，动态加载对应的 CSS 主题文件。
 *
 * 工作流程:
 * 1. 从 useServerUIConfig 获取客户端配置
 * 2. 读取配置中的 theme 字段（如 "synnovator", "default"）
 * 3. 动态创建 <link> 标签加载 /api/public/themes/{theme}.css
 * 4. 如果主题不存在，自动回退到 default 主题
 *
 * 使用示例:
 * ```tsx
 * function App() {
 *   useClientTheme();
 *   return <Router>...</Router>;
 * }
 * ```
 */
export function useClientTheme() {
  const { config, loading } = useServerUIConfig();
  const linkRef = useRef<HTMLLinkElement | null>(null);
  const loadedThemeRef = useRef<string | null>(null);

  useEffect(() => {
    if (loading) return;

    // 获取主题名称，默认为 'default'
    const themeName = config?.theme || 'default';

    // 如果主题没有变化，不需要重新加载
    if (loadedThemeRef.current === themeName) {
      return;
    }

    const linkId = 'oneauth-client-theme';

    // 移除旧的主题 CSS
    const existingLink = document.getElementById(linkId) as HTMLLinkElement | null;
    if (existingLink) {
      existingLink.remove();
    }

    // 创建新的 link 元素
    const link = document.createElement('link');
    link.id = linkId;
    link.rel = 'stylesheet';
    link.href = `/api/public/themes/${themeName}.css`;

    // 错误处理：如果主题加载失败，回退到 default
    link.onerror = () => {
      if (themeName !== 'default') {
        console.warn(`[Theme] Theme "${themeName}" failed to load, falling back to default`);
        link.href = '/api/public/themes/default.css';
      } else {
        console.error('[Theme] Default theme failed to load');
      }
    };

    link.onload = () => {
      console.log(`[Theme] Loaded theme: ${themeName}`);
      loadedThemeRef.current = themeName;
    };

    // 添加到 head
    document.head.appendChild(link);
    linkRef.current = link;

    // 设置 body 属性，用于 CSS 选择器
    document.body.setAttribute('data-theme', themeName);

    // 清理函数
    return () => {
      // 注意：不在这里移除 link，因为可能只是组件重渲染
      // link 的移除在下次 effect 执行时处理
    };
  }, [config?.theme, loading]);

  // 组件卸载时清理
  useEffect(() => {
    return () => {
      if (linkRef.current) {
        linkRef.current.remove();
        linkRef.current = null;
      }
      document.body.removeAttribute('data-theme');
    };
  }, []);
}

/**
 * 获取当前主题名称
 */
export function useThemeName(): string {
  const { config } = useServerUIConfig();
  return config?.theme || 'default';
}
