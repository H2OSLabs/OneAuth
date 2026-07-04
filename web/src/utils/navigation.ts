/**
 * 导航工具函数
 * 用于在页面跳转时保留必要的 URL 参数（如样式参数 client_id）
 */

// 需要在页面跳转时保留的参数列表
const PRESERVED_PARAMS = [
  'client_id',      // 客户端标识，用于加载客户端主题
  'mode',           // 显示模式（popup 等）
  'return_to',      // 登录成功后的返回地址
  'login_challenge', // OAuth2 登录挑战
];

/**
 * 构建保留必要参数的导航路径
 * @param basePath 目标路径（如 '/login'）
 * @param currentParams 当前页面的 URLSearchParams
 * @param extraParams 额外要添加的参数
 * @returns 带参数的完整路径
 */
export function buildNavigatePath(
  basePath: string,
  currentParams: URLSearchParams,
  extraParams: Record<string, string> = {}
): string {
  const newParams = new URLSearchParams();

  // 保留必要的参数
  PRESERVED_PARAMS.forEach(key => {
    const value = currentParams.get(key);
    if (value) {
      newParams.set(key, value);
    }
  });

  // 添加额外参数（会覆盖保留的参数）
  Object.entries(extraParams).forEach(([key, value]) => {
    if (value) {
      newParams.set(key, value);
    }
  });

  const queryString = newParams.toString();
  return queryString ? `${basePath}?${queryString}` : basePath;
}

/**
 * 创建一个绑定了当前参数的导航路径构建器
 * @param searchParams 当前页面的 URLSearchParams
 * @returns 路径构建函数
 */
export function createNavigatePathBuilder(searchParams: URLSearchParams) {
  return (basePath: string, extraParams: Record<string, string> = {}) => {
    return buildNavigatePath(basePath, searchParams, extraParams);
  };
}
