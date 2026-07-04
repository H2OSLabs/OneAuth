import { useState, useEffect } from 'react';
import { useSearchParams } from 'react-router-dom';
import { kratosClient } from '../services/kratos-sdk';

export function useKratosFlow<T = any>(
  flowType: 'login' | 'registration' | 'recovery' | 'settings' | 'verification',
  initFlow: () => Promise<T>
) {
  const [searchParams] = useSearchParams();
  const [flow, setFlow] = useState<T | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const flowId = searchParams.get('flow');
    const logoutParam = searchParams.get('logout');

    // 如果是登出后重定向，直接初始化新 flow，忽略旧的 flow 参数
    if (logoutParam) {
      initialize();
    } else if (flowId) {
      // 从 URL 获取已有的 flow
      fetchFlow(flowId);
    } else {
      // 初始化新的 flow
      initialize();
    }
  }, [searchParams]);

  async function fetchFlow(flowId: string) {
    try {
      let response;
      switch (flowType) {
        case 'login':
          response = await kratosClient.getLoginFlow({ id: flowId });
          break;
        case 'registration':
          response = await kratosClient.getRegistrationFlow({ id: flowId });
          break;
        case 'recovery':
          response = await kratosClient.getRecoveryFlow({ id: flowId });
          break;
        case 'settings':
          response = await kratosClient.getSettingsFlow({ id: flowId });
          break;
        case 'verification':
          response = await kratosClient.getVerificationFlow({ id: flowId });
          break;
      }
      setFlow(response.data as T);
      setLoading(false);
    } catch (err) {
      // Flow 过期或无效，重新初始化
      console.warn(`Flow ${flowId} is invalid or expired, initializing new flow`);
      await initialize();
    }
  }

  async function initialize() {
    try {
      const data = await initFlow();
      setFlow(data);

      // 更新 URL
      window.history.replaceState(
        {},
        '',
        `?flow=${(data as any).id}`
      );
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  return {
    flow,
    loading,
    error,
    refetch: initialize,
  };
}
