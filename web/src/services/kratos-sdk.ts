/**
 * Ory Kratos Client SDK 单例和配置
 * 使用官方 @ory/kratos-client
 */
import { Configuration, FrontendApi } from '@ory/kratos-client';
import axios from 'axios';

/**
 * CSRF Token 管理
 * 从 Kratos flow 响应中自动提取并缓存 CSRF token
 */
const csrfTokenCache = new Map<string, string>();

// 从 flow UI 节点中提取 CSRF token
function extractCsrfToken(flow: any): string {
  if (!flow?.ui?.nodes) return '';

  const csrfNode = flow.ui.nodes.find(
    (node: any) => node.attributes?.name === 'csrf_token'
  );

  return csrfNode?.attributes?.value || '';
}

// 缓存 flow 的 CSRF token
function cacheFlowCsrfToken(flowId: string, flow: any): string {
  const token = extractCsrfToken(flow);
  if (token && flowId) {
    csrfTokenCache.set(flowId, token);
  }
  return token;
}

// 获取缓存的 CSRF token
function getCachedCsrfToken(flowId: string): string {
  return csrfTokenCache.get(flowId) || '';
}

// 创建自定义 axios 实例
const axiosInstance = axios.create({
  baseURL: '',
  withCredentials: true, // 重要：携带 Cookie
});

// 请求拦截器：自动添加 CSRF token
axiosInstance.interceptors.request.use(
  (config) => {
    console.log('🔧 SDK 拦截器 - 原始请求:', {
      method: config.method,
      url: config.url,
      data: config.data,
    });

    // 只对 POST/PUT/PATCH/DELETE 请求自动添加 CSRF token
    if (['post', 'put', 'patch', 'delete'].includes(config.method?.toLowerCase() || '')) {
      // 从 URL 参数中提取 flow ID
      const url = new URL(config.url || '', window.location.origin);
      const flowId = url.searchParams.get('flow');

      if (flowId) {
        const cachedToken = getCachedCsrfToken(flowId);
        console.log('🔧 SDK 拦截器 - CSRF Token:', cachedToken);

        // 如果缓存中有 token，且请求体中没有 csrf_token，则自动添加
        if (cachedToken && config.data) {
          if (typeof config.data === 'string') {
            // 处理字符串形式的 JSON
            try {
              const dataObj = JSON.parse(config.data);
              if (!dataObj.csrf_token) {
                dataObj.csrf_token = cachedToken;
                config.data = JSON.stringify(dataObj);
                console.log('� SDK 拦截器 - 添加 CSRF 后:', dataObj);
              }
            } catch (e) {
              console.warn('Failed to parse request data:', e);
            }
          } else if (typeof config.data === 'object' && !config.data.csrf_token) {
            config.data.csrf_token = cachedToken;
            console.log('🔧 SDK 拦截器 - 添加 CSRF 后:', config.data);
          }
        }
      }
    }

    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// 响应拦截器：自动缓存 CSRF token + 处理 400 响应
axiosInstance.interceptors.response.use(
  (response) => {
    // 如果响应包含 flow 数据，自动缓存其 CSRF token
    const flow = response.data;
    if (flow?.id && flow?.ui?.nodes) {
      cacheFlowCsrfToken(flow.id, flow);
      console.log('✅ SDK 拦截器 - 缓存 CSRF token:', flow.id);
    }

    return response;
  },
  (error) => {
    // 统一处理 Kratos 的 400 响应
    if (error.response?.status === 400) {
      const flowData = error.response?.data;

      console.log('🔍 SDK - Kratos 400 响应:', {
        url: error.config?.url,
        method: error.config?.method,
        state: flowData?.state,
        active: flowData?.active,
        hasUIMessages: !!flowData?.ui?.messages?.length,
      });

      // 如果响应包含 flow 数据，缓存其 CSRF token
      if (flowData?.id && flowData?.ui?.nodes) {
        cacheFlowCsrfToken(flowData.id, flowData);
      }

      // 检查是否有错误消息
      const hasErrors = flowData?.ui?.messages?.some((msg: any) => msg.type === 'error');
      if (hasErrors) {
        console.error('❌ SDK - Kratos 请求失败 (400 with errors)');
        return Promise.reject(error);
      }

      // 检查是否是验证码发送成功（没有错误消息）
      // Kratos 的 state 通常是 sent_email 或 sent_sms
      const isCodeSent = flowData?.state?.startsWith('sent_');

      if (isCodeSent) {
        console.log('✅ SDK - 验证码已发送 (400 -> 200):', {
          state: flowData.state,
          active: flowData.active,
        });

        // 转换为成功的响应
        return Promise.resolve({
          ...error.response,
          status: 200,
          statusText: 'OK',
          data: flowData
        });
      }
    }

    console.error('❌ SDK 错误:', {
      status: error.response?.status,
      data: error.response?.data,
      url: error.config?.url,
    });
    return Promise.reject(error);
  }
);

// 创建 Kratos 配置
const configuration = new Configuration({
  basePath: '/api/kratos', // 🔄 使用 OneAuth 代理端点
  baseOptions: {
    withCredentials: true,
  },
});

// 创建 FrontendApi 单例，使用自定义 axios 实例
export const kratosClient = new FrontendApi(configuration, '', axiosInstance);

// 导出配置以便其他地方使用
export { configuration };

export default kratosClient;
