# OneAuth 文档目录

**最后更新**: 2025-11-30

---

## 📚 核心文档 (推荐阅读)

### 1. 系统实现与架构

#### [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md) ⭐⭐⭐⭐⭐
**OneAuth 系统实现完整指南**

**版本**: v2.1.0 | **状态**: ✅ 生产就绪

**内容概览**:
- 系统整体架构和组件关系
- 核心组件详解 (OneAuth, Kratos, Hydra)
- Web 端集成 (OAuth2 + PKCE，已实现)
- 小程序端集成 (已实现)
- 业务后端集成方案
- 认证流程时序图
- 部署架构和扩展策略

**适用人群**: 所有开发者、架构师、运维人员

---

#### [API_DOCUMENTATION.md](./API_DOCUMENTATION.md) ⭐⭐⭐⭐⭐
**OneAuth API 接口完整文档**

**版本**: v3.2.0 | **最后更新**: 2025-11-30

**内容概览**:
- 所有 API 端点详细说明
- 认证方式 (OAuth2 Bearer Token, Session Cookie)
- SMS 短信服务
- 微信 OAuth 集成
- Web OAuth2 完整流程 (已实现)
- 小程序 Native OAuth
- Token 验证和刷新
- 完整使用示例

**适用人群**: 前端开发者、后端开发者、API 集成者

---

### 2. Synnovator 项目文档

#### [SYNNOVATOR_OAUTH2_IMPLEMENTATION.md](./SYNNOVATOR_OAUTH2_IMPLEMENTATION.md) ⭐⭐⭐⭐
**Synnovator Web 端 OAuth2 实现文档**

**版本**: v2.1.0 | **最后更新**: 2025-11-30

**内容概览**:
- Synnovator Frontend OAuth2 集成详解
- Backend 代理模式实现
- 完整 PKCE 流程
- 环境配置和 Hydra 客户端设置
- 常见问题和调试指南

**适用人群**: Synnovator 项目开发者

---

#### [SYNNOVATOR_MIGRATION_FINAL.md](./SYNNOVATOR_MIGRATION_FINAL.md) ⭐⭐⭐⭐
**Synnovator 从 Keycloak 迁移到 OneAuth 最终方案**

**版本**: v2.1.0 | **最后更新**: 2025-11-30

**内容概览**:
- Keycloak vs OneAuth 对比
- 迁移策略和步骤
- OAuth2 + PKCE 集成状态
- 用户数据迁移方案
- 测试和验证清单

**适用人群**: Synnovator 项目迁移负责人、架构师

---

### 3. 专项技术文档

#### [OAUTH2_PKCE_IMPLEMENTATION.md](./OAUTH2_PKCE_IMPLEMENTATION.md) ⭐⭐⭐⭐
**OAuth2 + PKCE 实现完整指南**

**最后更新**: 2025-11-30

**内容概览**:
- PKCE 原理和安全机制
- Frontend 实现 (React + Vite)
- Backend 实现 (Elixir + Phoenix)
- Hydra 配置
- 完整代码示例
- 故障排查指南

**适用人群**: OAuth2 集成开发者、安全工程师

---

#### [CLIENT_INTEGRATION_GUIDE.md](./CLIENT_INTEGRATION_GUIDE.md) ⭐⭐⭐
**OneAuth 客户端集成指南**

**最后更新**: 2025-11-26

**内容概览**:
- Web 端集成 (Session Cookie 模式)
- 小程序端集成
- 集成步骤和代码示例
- 最佳实践

**适用人群**: 新项目集成开发者

---

#### [FRONTEND_REDIRECT_GUIDE.md](./FRONTEND_REDIRECT_GUIDE.md) ⭐⭐
**前端重定向功能指南**

**最后更新**: 2025-12-25

**内容概览**:
- `return_to` 参数使用说明
- 前端跳转代码示例
- 登录/注册后自动返回原页面配置

**适用人群**: 前端开发者

---

### 4. 基础配置文档

#### [PRODUCTION_DEPLOYMENT.md](./PRODUCTION_DEPLOYMENT.md) ⭐⭐⭐
**OneAuth 生产环境部署指南**

**最后更新**: 2025-11-18

**内容概览**:
- 生产环境架构
- Docker Compose 配置
- 环境变量设置
- 数据库配置
- 监控和日志

**适用人群**: 运维人员、DevOps 工程师

---

#### [KRATOS_CONFIG.md](./KRATOS_CONFIG.md) ⭐⭐
**Ory Kratos 配置说明**

**最后更新**: 2025-11-05

**内容概览**:
- Kratos 基本配置
- SMS/邮件 Courier 配置
- 登录/注册流程配置

**适用人群**: OneAuth 维护者

---

#### [KRATOS_DOWNLOAD.md](./KRATOS_DOWNLOAD.md) ⭐
**Ory Kratos 下载和安装**

**最后更新**: 2025-11-04

**内容概览**:
- Kratos 二进制下载
- Docker 镜像使用
- 初始化和运行

**适用人群**: 新手开发者

---

## 🗄️ 归档文档 (Archived)

以下文档已过时或与当前实现不符，已移动到 `archived/` 目录供参考：

### 规划类文档 (已实现)
- `CLIENT_ADAPTER_FLOW.md` - 客户端适配流程 (已被 IMPLEMENTATION_GUIDE.md 取代)
- `FRONTEND_OAUTH2_IMPLEMENTATION.md` - 前端 OAuth2 实现 (已被 SYNNOVATOR_OAUTH2_IMPLEMENTATION.md 取代)
- `OAUTH2_MULTI_CHANNEL_PLAN.md` - OAuth2 多渠道计划 (已实现)
- `WEB_OAUTH2_MIGRATION_PLAN.md` - Web OAuth2 迁移计划 (已完成)
- `SYNNOVATOR_MIGRATION_PLAN.md` - 迁移计划 v1 (已被 SYNNOVATOR_MIGRATION_FINAL.md 取代)
- `SYNNOVATOR_MIGRATION_PLAN_V2.md` - 迁移计划 v2 (已被 SYNNOVATOR_MIGRATION_FINAL.md 取代)

### 策略设计文档 (已过时)
- `HYBRID_API_STRATEGY.md` - 混合 API 策略 (架构已变更)
- `PRACTICAL_API_STRATEGY.md` - 实用 API 策略 (架构已变更)
- `SYNNOVATOR_BACKEND_STRATEGY.md` - 后端策略 (已被 IMPLEMENTATION_GUIDE.md 取代)
- `UNIFIED_API_DESIGN.md` - 统一 API 设计 (架构已变更)

### 实现总结文档 (已过时)
- `OAUTH2_IMPLEMENTATION_SUMMARY.md` - OAuth2 实现总结 (已被 API_DOCUMENTATION.md 取代)
- `OAUTH2_NATIVE_IMPLEMENTATION.md` - Native OAuth 实现 (已被 IMPLEMENTATION_GUIDE.md 取代)
- `WEB_OAUTH2_COMPATIBILITY.md` - Web OAuth2 兼容性 (已被 SYNNOVATOR_OAUTH2_IMPLEMENTATION.md 取代)

### 技术迁移文档 (已过时)
- `KEYCLOAK_MIGRATION.md` - Keycloak 迁移 (已被 SYNNOVATOR_MIGRATION_FINAL.md 取代)

### 特定组件文档 (已过时)
- `ONEAUTH_IMPLEMENTATION_GUIDE.md` - OneAuth 实现指南 v1 (已被 IMPLEMENTATION_GUIDE.md v2.1 取代)
- `WECHAT_APP_ONEAUTH_ADAPTER.md` - 微信小程序适配器 (已集成到 IMPLEMENTATION_GUIDE.md)
- `WECHAT_HYDRA_OIDC.md` - 微信 Hydra OIDC (已集成到 IMPLEMENTATION_GUIDE.md)

---

## 📖 文档阅读建议

### 新手入门
1. 阅读 [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md) 了解系统架构
2. 阅读 [API_DOCUMENTATION.md](./API_DOCUMENTATION.md) 了解 API 使用
3. 根据项目需求选择对应的集成文档

### Web 端集成
1. [SYNNOVATOR_OAUTH2_IMPLEMENTATION.md](./SYNNOVATOR_OAUTH2_IMPLEMENTATION.md) - Synnovator 实现参考
2. [OAUTH2_PKCE_IMPLEMENTATION.md](./OAUTH2_PKCE_IMPLEMENTATION.md) - PKCE 详细实现
3. [CLIENT_INTEGRATION_GUIDE.md](./CLIENT_INTEGRATION_GUIDE.md) - 通用集成指南
4. [FRONTEND_REDIRECT_GUIDE.md](./FRONTEND_REDIRECT_GUIDE.md) - 登录跳转指南

### 小程序端集成
1. [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md) - 查看小程序端集成章节
2. [API_DOCUMENTATION.md](./API_DOCUMENTATION.md) - 查看 Native OAuth API

### 生产部署
1. [PRODUCTION_DEPLOYMENT.md](./PRODUCTION_DEPLOYMENT.md) - 部署架构和配置
2. [IMPLEMENTATION_GUIDE.md](./IMPLEMENTATION_GUIDE.md) - 查看部署架构章节

---

## 🔄 文档维护

### 更新频率
- **核心文档**: 重大功能变更时更新
- **项目文档**: 实现变更时及时更新
- **配置文档**: 配置变更时更新

### 归档策略
- 功能已实现的规划文档 → 归档
- 被新版本取代的文档 → 归档
- 架构已变更的设计文档 → 归档
- 保留历史参考价值的文档 → 归档但可查阅

---

**维护团队**: OneAuth Team @ H2OS Labs
**问题反馈**: [GitHub Issues](https://github.com/h2os/one-auth/issues)
