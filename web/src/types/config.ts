// Keycloak配置类型
export interface KeycloakConfig {
  client_id: string;
  client_secret?: string;
  realm: string;
  url: string;
}

// 应用配置类型
export interface AppConfig {
  keycloak: KeycloakConfig;
}
