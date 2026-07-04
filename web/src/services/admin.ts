import axios from 'axios';

const api = axios.create({
  withCredentials: true,
});

// ---------- Admin Auth ----------

export interface AdminMe {
  identity_id: string;
  traits: Record<string, unknown>;
  is_admin: boolean;
  roles?: string[];
  permissions?: string[];
}

// Permission check helper
export function hasPermission(me: AdminMe | null, perm: string): boolean {
  if (!me) return false;
  const perms = me.permissions || [];
  return perms.includes('*') || perms.includes(perm);
}

export async function getAdminMe(): Promise<AdminMe> {
  const { data } = await api.get('/admin/api/me');
  return data;
}

// ---------- Stats ----------

export interface AdminStats {
  total_users: number;
  total_users_exact: boolean;
  total_clients: number;
}

export async function getAdminStats(): Promise<AdminStats> {
  const { data } = await api.get('/admin/api/stats');
  return data;
}

// ---------- Identity (User) Management ----------

export interface KratosIdentity {
  id: string;
  schema_id: string;
  schema_url: string;
  state: string;
  state_changed_at: string;
  traits: {
    email?: string;
    phone?: string;
    username?: string;
    display_name?: string;
    name?: { first?: string; last?: string };
    avatar?: string;
  };
  verifiable_addresses?: Array<{
    id: string;
    value: string;
    verified: boolean;
    via: string;
    status: string;
  }>;
  recovery_addresses?: Array<{
    id: string;
    value: string;
    via: string;
  }>;
  metadata_public?: Record<string, unknown>;
  metadata_admin?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface ListIdentitiesParams {
  page_size?: number;
  page_token?: string;
  credentials_identifier?: string;
}

export interface ListIdentitiesResult {
  identities: KratosIdentity[];
  total_count: number;
  next_page_token?: string;
}

export async function listIdentities(params: ListIdentitiesParams = {}): Promise<ListIdentitiesResult> {
  const query = new URLSearchParams();
  if (params.page_size) query.set('page_size', String(params.page_size));
  if (params.page_token) query.set('page_token', params.page_token);
  if (params.credentials_identifier) query.set('credentials_identifier', params.credentials_identifier);

  const resp = await api.get(`/admin/api/identities?${query.toString()}`);
  // X-Total-Count 可能不被 Kratos 返回，fallback 到数组长度
  const headerCount = parseInt(resp.headers['x-total-count'] || '0', 10);
  const totalCount = headerCount > 0 ? headerCount : (Array.isArray(resp.data) ? resp.data.length : 0);

  // 从 Link header 解析下一页 token
  let nextPageToken: string | undefined;
  const linkHeader = resp.headers['link'];
  if (linkHeader) {
    const nextMatch = linkHeader.match(/<[^>]*[?&]page_token=([^&>]+)[^>]*>;\s*rel="next"/);
    if (nextMatch) {
      nextPageToken = nextMatch[1];
    }
  }

  return {
    identities: resp.data,
    total_count: totalCount,
    next_page_token: nextPageToken,
  };
}

export async function getIdentity(id: string): Promise<KratosIdentity> {
  const { data } = await api.get(`/admin/api/identities/${id}`);
  return data;
}

export interface UpdateIdentityPayload {
  schema_id: string;
  state: string;
  traits: Record<string, unknown>;
  metadata_public?: Record<string, unknown>;
  metadata_admin?: Record<string, unknown>;
}

export async function updateIdentity(id: string, payload: UpdateIdentityPayload): Promise<KratosIdentity> {
  const { data } = await api.put(`/admin/api/identities/${id}`, payload);
  return data;
}

export async function deleteIdentity(id: string): Promise<void> {
  await api.delete(`/admin/api/identities/${id}`);
}

export async function setIdentityState(id: string, state: 'active' | 'inactive'): Promise<KratosIdentity> {
  const { data } = await api.patch(`/admin/api/identities/${id}/state`, { state });
  return data;
}

export async function adminVerifyAddress(id: string, address: string): Promise<void> {
  await api.post(`/admin/api/identities/${id}/verify`, { address });
}

export async function adminSendVerification(address: string): Promise<void> {
  await api.post('/admin/api/verification', { address });
}

export interface KratosSession {
  id: string;
  active: boolean;
  expires_at: string;
  authenticated_at: string;
  issued_at: string;
  devices?: Array<{
    ip_address?: string;
    user_agent?: string;
    location?: string;
  }>;
}

export async function listIdentitySessions(id: string): Promise<KratosSession[]> {
  const { data } = await api.get(`/admin/api/identities/${id}/sessions`);
  return data;
}

// ---------- OAuth2 Client Management ----------

export interface HydraClient {
  client_id: string;
  client_name?: string;
  client_secret?: string;
  client_uri?: string;
  redirect_uris?: string[];
  grant_types?: string[];
  response_types?: string[];
  scope?: string;
  token_endpoint_auth_method?: string;
  skip_consent?: boolean;
  skip_logout_consent?: boolean;
  created_at?: string;
  updated_at?: string;
  metadata?: Record<string, unknown>;
  [key: string]: unknown;
}

export async function listClients(): Promise<HydraClient[]> {
  const { data } = await api.get('/admin/api/clients');
  return data;
}

export async function getClient(id: string): Promise<HydraClient> {
  const { data } = await api.get(`/admin/api/clients/${id}`);
  return data;
}

export async function createClient(payload: Partial<HydraClient>): Promise<HydraClient> {
  const { data } = await api.post('/admin/api/clients/create', payload);
  return data;
}

export async function updateClient(id: string, payload: Partial<HydraClient>): Promise<HydraClient> {
  const { data } = await api.put(`/admin/api/clients/${id}`, payload);
  return data;
}

export async function deleteClient(id: string): Promise<void> {
  await api.delete(`/admin/api/clients/${id}`);
}

// ---------- Scope Management ----------

export interface ScopeDefinition {
  name: string;
  description: string;
  builtin: boolean;
}

export async function listScopes(): Promise<ScopeDefinition[]> {
  const { data } = await api.get('/admin/api/scopes');
  return data;
}

export async function createScope(payload: Omit<ScopeDefinition, 'builtin'>): Promise<ScopeDefinition> {
  const { data } = await api.post('/admin/api/scopes', payload);
  return data;
}

export async function updateScope(name: string, payload: { description: string }): Promise<void> {
  await api.put(`/admin/api/scopes/${encodeURIComponent(name)}`, payload);
}

export async function deleteScope(name: string): Promise<void> {
  await api.delete(`/admin/api/scopes/${encodeURIComponent(name)}`);
}

// ---------- OIDC Providers ----------

export interface OIDCFieldSpec {
  name: string;
  label: string;
  label_en: string;
  type: 'string' | 'secret' | 'url' | 'textarea' | 'select';
  required: boolean;
  sensitive: boolean;
  default?: unknown;
  help?: string;
  help_en?: string;
  options?: string[];
  validation?: string;
}

export interface OIDCTypeMeta {
  type: string;
  display_name: string;
  display_name_en: string;
  group: 'native' | 'custom';
  kratos_version?: string;
  last_synced_at?: string;
  fields: OIDCFieldSpec[];
  default_mapper: string;
}

export interface OIDCTypeListing {
  native: OIDCTypeMeta[];
  custom: OIDCTypeMeta[];
}

export interface OIDCProvider {
  id: string;
  type: string;
  label?: string;
  client_id: string;
  config: Record<string, unknown>;
  enabled: boolean;
  updated_at?: string;
  updated_by?: string;
  decryption_ok?: boolean;
}

export async function listProviderTypes(): Promise<OIDCTypeListing> {
  const { data } = await api.get<OIDCTypeListing>('/admin/api/providers/types');
  return data;
}

export async function listProviders(): Promise<OIDCProvider[]> {
  const { data } = await api.get<{ providers: OIDCProvider[] }>('/admin/api/providers');
  return data.providers;
}

export async function createProvider(body: {
  id: string;
  type: string;
  label?: string;
  client_id: string;
  config: Record<string, unknown>;
}): Promise<{ ok: boolean; hydra_sync_warning?: string }> {
  const { data } = await api.post('/admin/api/providers', body);
  return data;
}

export async function updateProvider(
  id: string,
  body: { label?: string; client_id?: string; config: Record<string, unknown> },
): Promise<void> {
  await api.put(`/admin/api/providers/${id}`, body);
}

export async function deleteProvider(id: string): Promise<void> {
  await api.delete(`/admin/api/providers/${id}`);
}

export async function toggleProvider(id: string): Promise<{ enabled: boolean }> {
  const { data } = await api.patch<{ enabled: boolean }>(`/admin/api/providers/${id}/toggle`);
  return data;
}

// ---------- Roles ----------

export interface RoleDefinition {
  key: string;
  name: string;
  description: string;
  permissions: string[];
}

export async function listRoles(): Promise<RoleDefinition[]> {
  const { data } = await api.get('/admin/api/roles');
  return data;
}

// ---------- Account Lockout ----------

export interface LockoutStatus {
  identifier: string;
  failures: number;
  locked: boolean;
  locked_until?: string;
  remaining_seconds?: number;
}

export async function listLockedAccounts(): Promise<LockoutStatus[]> {
  const { data } = await api.get('/admin/api/lockout');
  return data || [];
}

export async function getLockoutStatus(identifier: string): Promise<LockoutStatus> {
  const { data } = await api.get(`/admin/api/lockout/${encodeURIComponent(identifier)}`);
  return data;
}

export async function unlockAccount(identifier: string): Promise<void> {
  await api.delete(`/admin/api/lockout/${encodeURIComponent(identifier)}`);
}

// ---------- Rate Limiting ----------

export interface RateLimitRule {
  name: string;
  pattern: string;
  method: string;
  key: string;
  limit: number;
  window: string;
  description?: string;
}

export interface RateLimitConfig {
  enabled: boolean;
  rules: RateLimitRule[];
}

export async function getRateLimitConfig(): Promise<RateLimitConfig> {
  const { data } = await api.get('/admin/api/ratelimit');
  return data;
}

export async function updateRateLimitConfig(config: RateLimitConfig): Promise<void> {
  await api.put('/admin/api/ratelimit', config);
}

// ---------- System Config Status ----------

export interface ConfigFileStatus {
  name: string;
  path: string;
  loaded: boolean;
  last_modified?: string;
  last_reload?: string;
  error?: string;
}

export interface SystemConfig {
  lockout: { threshold: number; duration: string; enabled: boolean };
  ratelimit: { enabled: boolean; rules_count: number };
  rbac: { enabled: boolean; roles_count: number };
  audit: { enabled: boolean; dsn_configured: boolean };
  config_files: ConfigFileStatus[];
}

export async function getSystemConfig(): Promise<SystemConfig> {
  const { data } = await api.get('/admin/api/system/config');
  return data;
}

// ---------- Audit Logs ----------

export interface AuditLog {
  id: number;
  timestamp: string;
  actor_id: string;
  actor_email: string;
  action: string;
  resource: string;
  resource_id: string;
  detail?: Record<string, unknown>;
  ip_address: string;
  user_agent: string;
}

export interface AuditLogFilter {
  page?: number;
  per_page?: number;
  start_date?: string;
  end_date?: string;
  actor_id?: string;
  action?: string;
  resource?: string;
  resource_id?: string;
}

export interface AuditLogResult {
  logs: AuditLog[];
  total: number;
  page: number;
  per_page: number;
}

export async function exportAuditLogs(filter: AuditLogFilter = {}): Promise<Blob> {
  const query = new URLSearchParams();
  if (filter.start_date) query.set('start_date', filter.start_date);
  if (filter.end_date) query.set('end_date', filter.end_date);
  if (filter.actor_id) query.set('actor_id', filter.actor_id);
  if (filter.action) query.set('action', filter.action);
  if (filter.resource) query.set('resource', filter.resource);
  query.set('format', 'csv');
  query.set('per_page', '10000');

  const resp = await api.get(`/admin/api/audit-logs?${query.toString()}`, {
    responseType: 'blob',
  });
  return resp.data;
}

export async function listAuditLogs(filter: AuditLogFilter = {}): Promise<AuditLogResult> {
  const query = new URLSearchParams();
  if (filter.page) query.set('page', String(filter.page));
  if (filter.per_page) query.set('per_page', String(filter.per_page));
  if (filter.start_date) query.set('start_date', filter.start_date);
  if (filter.end_date) query.set('end_date', filter.end_date);
  if (filter.actor_id) query.set('actor_id', filter.actor_id);
  if (filter.action) query.set('action', filter.action);
  if (filter.resource) query.set('resource', filter.resource);
  if (filter.resource_id) query.set('resource_id', filter.resource_id);

  const { data } = await api.get(`/admin/api/audit-logs?${query.toString()}`);
  return data;
}
