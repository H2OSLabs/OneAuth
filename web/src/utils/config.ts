import yaml from 'js-yaml';
import type { AppConfig } from '../types/config';

// 从环境变量获取配置
export function getConfigFromEnv(): AppConfig {
  return {
    keycloak: {
      url: import.meta.env.VITE_KEYCLOAK_URL || 'http://auth.h2os.cloud',
      realm: import.meta.env.VITE_KEYCLOAK_REALM || 'h2oslabs',
      client_id: import.meta.env.VITE_KEYCLOAK_CLIENT_ID || 'synnovator-admin',
      client_secret: import.meta.env.VITE_KEYCLOAK_CLIENT_SECRET,
    },
  };
}

// 从config.yaml加载配置（备用方案）
export async function loadConfigFromYaml(): Promise<AppConfig | null> {
  try {
    const response = await fetch('/config.yaml');
    if (!response.ok) {
      return null;
    }
    const text = await response.text();
    const config = yaml.load(text) as AppConfig;
    return config;
  } catch (error) {
    console.error('Failed to load config.yaml:', error);
    return null;
  }
}

// 获取配置（优先使用环境变量）
export async function getConfig(): Promise<AppConfig> {
  const envConfig = getConfigFromEnv();

  // 如果环境变量配置完整，直接使用
  if (envConfig.keycloak.url && envConfig.keycloak.realm && envConfig.keycloak.client_id) {
    return envConfig;
  }

  // 否则尝试从yaml加载
  const yamlConfig = await loadConfigFromYaml();
  if (yamlConfig) {
    return yamlConfig;
  }

  // 都失败则返回环境变量配置（即使不完整）
  return envConfig;
}

// 导出配置实例
let configInstance: AppConfig | null = null;

export async function initConfig(): Promise<AppConfig> {
  if (!configInstance) {
    configInstance = await getConfig();
  }
  return configInstance;
}

export function getConfigSync(): AppConfig {
  if (!configInstance) {
    return getConfigFromEnv();
  }
  return configInstance;
}
