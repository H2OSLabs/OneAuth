# Realm 多租户系统设计方案

**版本**: v1.0.0
**创建日期**: 2025-12-01
**状态**: 🎯 设计方案

---

## 目录

- [概述](#概述)
- [核心概念](#核心概念)
- [系统架构](#系统架构)
- [数据模型设计](#数据模型设计)
- [认证与授权](#认证与授权)
- [实现方案](#实现方案)
- [API 设计](#api-设计)
- [迁移策略](#迁移策略)
- [安全考虑](#安全考虑)
- [性能优化](#性能优化)
- [最佳实践](#最佳实践)

---

## 概述

### 什么是 Realm？

**Realm**（领域/域）是多租户系统中的**租户隔离单元**，类似于 Keycloak 的 Realm 概念。每个 Realm 代表一个**独立的组织/企业**，拥有：

- **独立的用户体系**：同一手机号/邮箱可以在不同 Realm 中存在
- **独立的数据空间**：Groups、Contents 等业务数据完全隔离
- **独立的配置**：品牌、域名、登录方式、权限策略
- **统一的认证系统**：所有 Realm 共享 OneAuth 认证基础设施

### 业务场景

#### 场景 1：SaaS 多租户
```
企业 A (realm_id: org-company-a)
├── 用户: alice@company-a.com, bob@company-a.com
├── 数据: 100+ Groups, 5000+ Contents
└── 配置: 自定义域名 app.company-a.com

企业 B (realm_id: org-company-b)
├── 用户: alice@company-b.com (同名邮箱，不同 Realm)
├── 数据: 50+ Groups, 2000+ Contents
└── 配置: 自定义域名 app.company-b.com
```

#### 场景 2：多品牌运营
```
SynTrust 主品牌 (realm_id: syntrust)
├── 面向个人用户
├── 公共 Groups 和 Contents
└── 使用主域名 app.syntrust.com

企业版 (realm_id: syntrust-enterprise)
├── 面向企业客户
├── 高级功能和数据隔离
└── 使用企业域名 enterprise.syntrust.com
```

### 设计目标

1. ✅ **数据隔离**：不同 Realm 的数据完全隔离，防止数据泄露
2. ✅ **灵活扩展**：支持无限数量的 Realm，按需创建
3. ✅ **性能优化**：查询自动带 Realm 过滤，避免全表扫描
4. ✅ **兼容性**：与现有 OAuth2 + PKCE 认证流程无缝集成
5. ✅ **管理便捷**：提供 Realm 管理界面和 API

---

## 核心概念

### 1. Realm（领域）

**定义**：租户的顶层隔离单元

**属性**：
- `id` (UUID): Realm 唯一标识
- `slug` (String): 人类可读的唯一标识，如 `syntrust`, `company-a`
- `name` (String): 显示名称，如 "SynTrust 主站"
- `domain` (String, 可选): 自定义域名，如 `app.company-a.com`
- `config` (JSONB): Realm 级别配置（品牌、登录方式等）
- `status` (Enum): active | suspended | archived
- `created_at`, `updated_at`

**示例**：
```elixir
%Realm{
  id: "550e8400-e29b-41d4-a716-446655440000",
  slug: "syntrust",
  name: "SynTrust 主站",
  domain: "app.syntrust.com",
  config: %{
    branding: %{
      logo_url: "https://cdn.syntrust.com/logo.png",
      primary_color: "#2A703C"
    },
    auth: %{
      allow_self_registration: true,
      require_email_verification: false
    }
  },
  status: :active
}
```

---

### 2. Realm Membership（成员关系）

**定义**：用户与 Realm 的关联关系

**属性**：
- `id` (UUID): 主键
- `realm_id` (UUID): 所属 Realm
- `user_id` (UUID): 用户 ID
- `role` (Enum): owner | admin | member | guest
- `joined_at` (DateTime): 加入时间
- `invited_by` (UUID, 可选): 邀请人
- `metadata` (JSONB): 扩展字段（部门、职位等）

**特性**：
- **一个用户可以属于多个 Realm**
- **同一用户在不同 Realm 可以有不同角色**
- **支持邀请机制**

**示例**：
```elixir
# Alice 在两个 Realm 中的成员关系
[
  %RealmMembership{
    realm_id: "realm-syntrust",
    user_id: "user-alice",
    role: :admin,  # Alice 是 SynTrust 的管理员
    joined_at: ~U[2025-01-01 00:00:00Z]
  },
  %RealmMembership{
    realm_id: "realm-company-a",
    user_id: "user-alice",
    role: :member,  # Alice 是 Company A 的普通成员
    joined_at: ~U[2025-06-01 00:00:00Z],
    invited_by: "user-bob"
  }
]
```

---

### 3. Realm-Scoped Resources（Realm 作用域资源）

**定义**：必须属于某个 Realm 的业务数据

**包含**：
- **Groups**：团队/群组
- **Contents**：内容/文档
- **Invitations**：邀请
- **Applications**：申请
- **Future**: Projects, Tasks, Files, etc.

**特性**：
- 每个资源都有 `realm_id` 字段
- 查询时自动过滤当前 Realm
- 跨 Realm 访问需要显式授权

---

### 4. Global Resources（全局资源）

**定义**：不受 Realm 限制的全局数据

**包含**：
- **Users**：用户（通过 RealmMembership 关联）
- **OAuth2 Tokens**：认证令牌（Hydra 管理）
- **System Configs**：系统配置

---

## 系统架构

### 1. 整体架构图

```
┌─────────────────────────────────────────────────────────────────┐
│                        Frontend Layer                           │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │  Web App     │  │  Mini App    │  │  Mobile App  │          │
│  │  (React)     │  │  (Taro)      │  │  (React      │          │
│  │              │  │              │  │   Native)    │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
└─────────────────────────────────────────────────────────────────┘
           │                 │                 │
           │ OAuth2 Token (含 realm_id claim) │
           ▼                 ▼                 ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Backend API Layer                           │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │        Realm Context Middleware (RealmPlug)              │  │
│  │  • 从 Token 提取 realm_id                                 │  │
│  │  • 验证用户 Realm Membership                              │  │
│  │  • 注入 conn.assigns.current_realm                        │  │
│  └──────────────────────────────────────────────────────────┘  │
│                          │                                      │
│  ┌───────────┬───────────┴───────────┬───────────┐             │
│  │           │                       │           │             │
│  ▼           ▼                       ▼           ▼             │
│ ┌─────┐  ┌─────┐                ┌─────┐     ┌─────┐           │
│ │Group│  │User │                │Realm│     │Content           │
│ │ API │  │ API │                │ API │     │ API │           │
│ └─────┘  └─────┘                └─────┘     └─────┘           │
│     │        │                      │           │              │
│     └────────┴──────────────────────┴───────────┘              │
│                          │                                      │
│                          ▼                                      │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │          Ecto Query Layer (RealmQuery)                   │  │
│  │  • 自动注入 where(realm_id: ^realm_id)                    │  │
│  │  • 防止跨 Realm 数据访问                                  │  │
│  └──────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Database Layer                             │
│  ┌───────────┐  ┌───────────┐  ┌───────────┐  ┌───────────┐   │
│  │  Realms   │  │   Users   │  │  Groups   │  │ Contents  │   │
│  │  Table    │  │  Table    │  │  Table    │  │  Table    │   │
│  │           │  │ (global)  │  │(realm_id) │  │(realm_id) │   │
│  └───────────┘  └───────────┘  └───────────┘  └───────────┘   │
│                       │                                         │
│                       ▼                                         │
│              ┌──────────────────┐                               │
│              │ Realm Memberships│                               │
│              │     (Join)       │                               │
│              └──────────────────┘                               │
└─────────────────────────────────────────────────────────────────┘
```

---

### 2. 认证流程集成

```
┌────────────────────────────────────────────────────────────────┐
│            OAuth2 + PKCE + Realm 认证流程                       │
└────────────────────────────────────────────────────────────────┘

1. 用户访问 Frontend (携带 realm 参数)
   URL: https://app.company-a.com
   或:  https://app.syntrust.com?realm=company-a

2. Frontend 发起 OAuth2 授权
   initiateOAuth2Login(returnUrl, realm: "company-a")

3. 跳转到 Hydra (state 包含 realm_id)
   /oauth2/auth?state=base64({ realm_id: "company-a", ... })

4. Hydra → OneAuth 登录页
   /login?login_challenge=xxx&realm=company-a

5. OneAuth 登录页显示 Realm 品牌
   - Logo: Company A 的 Logo
   - 配色: Company A 的品牌色

6. 用户登录（密码/SMS/微信）
   ✅ Kratos 验证身份

7. OneAuth 接受登录挑战
   POST /api/hydra/login/accept?login_challenge=xxx
   Body: { realm_id: "company-a" }

8. Hydra 生成授权码，回调 Frontend
   /callback?code=xxx&state=...

9. Frontend 调用 Backend OAuth Callback
   Body: { code, state (含 realm_id), code_verifier }

10. Backend 处理：
    ✅ 交换 Token (access_token, refresh_token)
    ✅ 解码 state，获取 realm_id
    ✅ 验证用户是否属于该 Realm (RealmMembership)
    ✅ 在 access_token 中注入 realm_id claim

11. 返回给 Frontend:
    {
      access_token: "ory_at_xxx...",
      refresh_token: "ory_rt_xxx...",
      user: { id, name, email },
      realm: { id: "company-a", name: "Company A", ... }
    }

12. Frontend 后续请求携带 access_token
    Authorization: Bearer <access_token (含 realm_id claim)>

13. Backend 中间件解析 Token
    ✅ 验证 Token (Hydra Introspection)
    ✅ 提取 realm_id claim
    ✅ 查询 Realm 和 RealmMembership
    ✅ 注入 conn.assigns.current_realm
```

---

## 数据模型设计

### 1. Realms 表

```elixir
# priv/repo/migrations/YYYYMMDDHHMMSS_create_realms.exs
defmodule Synnovator.Repo.Migrations.CreateRealms do
  use Ecto.Migration

  def change do
    create table(:realms, primary_key: false) do
      add :id, :binary_id, primary_key: true
      add :slug, :string, null: false  # 唯一标识，如 "syntrust", "company-a"
      add :name, :string, null: false  # 显示名称
      add :domain, :string             # 自定义域名 (可选)
      add :config, :map, default: %{}  # Realm 配置 (JSONB)
      add :status, :string, null: false, default: "active"  # active | suspended | archived
      add :metadata, :map, default: %{}  # 扩展字段

      timestamps(type: :utc_datetime)
    end

    create unique_index(:realms, [:slug])
    create unique_index(:realms, [:domain], where: "domain IS NOT NULL")
    create index(:realms, [:status])
  end
end
```

**Schema**:
```elixir
# lib/synnovator/realms/realm.ex
defmodule Synnovator.Realms.Realm do
  use Ecto.Schema
  import Ecto.Changeset

  @primary_key {:id, :binary_id, autogenerate: true}
  @foreign_key_type :binary_id

  @status_values ~w(active suspended archived)

  schema "realms" do
    field :slug, :string
    field :name, :string
    field :domain, :string
    field :config, :map, default: %{}
    field :status, :string, default: "active"
    field :metadata, :map, default: %{}

    has_many :realm_memberships, Synnovator.Realms.RealmMembership
    has_many :users, through: [:realm_memberships, :user]
    has_many :groups, Synnovator.Groups.Group

    timestamps(type: :utc_datetime)
  end

  def changeset(realm, attrs) do
    realm
    |> cast(attrs, [:slug, :name, :domain, :config, :status, :metadata])
    |> validate_required([:slug, :name])
    |> validate_length(:slug, min: 3, max: 50)
    |> validate_format(:slug, ~r/^[a-z0-9-]+$/, message: "只能包含小写字母、数字和连字符")
    |> validate_inclusion(:status, @status_values)
    |> unique_constraint(:slug)
    |> unique_constraint(:domain)
  end
end
```

---

### 2. Realm Memberships 表（用户-Realm 关联）

```elixir
# priv/repo/migrations/YYYYMMDDHHMMSS_create_realm_memberships.exs
defmodule Synnovator.Repo.Migrations.CreateRealmMemberships do
  use Ecto.Migration

  def change do
    create table(:realm_memberships, primary_key: false) do
      add :id, :binary_id, primary_key: true
      add :realm_id, references(:realms, type: :binary_id, on_delete: :delete_all), null: false
      add :user_id, references(:users, type: :binary_id, on_delete: :delete_all), null: false
      add :role, :string, null: false, default: "member"  # owner | admin | member | guest
      add :joined_at, :utc_datetime, null: false
      add :invited_by, references(:users, type: :binary_id, on_delete: :nilify_all)
      add :metadata, :map, default: %{}  # 扩展字段（部门、职位等）

      timestamps(type: :utc_datetime)
    end

    # 复合唯一索引：同一用户在同一 Realm 中只能有一个成员关系
    create unique_index(:realm_memberships, [:realm_id, :user_id])
    create index(:realm_memberships, [:user_id])
    create index(:realm_memberships, [:role])
  end
end
```

**Schema**:
```elixir
# lib/synnovator/realms/realm_membership.ex
defmodule Synnovator.Realms.RealmMembership do
  use Ecto.Schema
  import Ecto.Changeset

  @primary_key {:id, :binary_id, autogenerate: true}
  @foreign_key_type :binary_id

  @roles ~w(owner admin member guest)

  schema "realm_memberships" do
    field :role, :string, default: "member"
    field :joined_at, :utc_datetime
    field :metadata, :map, default: %{}

    belongs_to :realm, Synnovator.Realms.Realm
    belongs_to :user, Synnovator.Accounts.User
    belongs_to :inviter, Synnovator.Accounts.User, foreign_key: :invited_by

    timestamps(type: :utc_datetime)
  end

  def changeset(membership, attrs) do
    membership
    |> cast(attrs, [:realm_id, :user_id, :role, :joined_at, :invited_by, :metadata])
    |> validate_required([:realm_id, :user_id, :role])
    |> validate_inclusion(:role, @roles)
    |> put_joined_at()
    |> unique_constraint([:realm_id, :user_id])
  end

  defp put_joined_at(changeset) do
    case get_field(changeset, :joined_at) do
      nil -> put_change(changeset, :joined_at, DateTime.utc_now())
      _ -> changeset
    end
  end
end
```

---

### 3. 为现有表添加 realm_id

#### Groups 表

```elixir
# priv/repo/migrations/YYYYMMDDHHMMSS_add_realm_id_to_groups.exs
defmodule Synnovator.Repo.Migrations.AddRealmIdToGroups do
  use Ecto.Migration

  def change do
    alter table(:groups) do
      add :realm_id, references(:realms, type: :binary_id, on_delete: :delete_all)
    end

    create index(:groups, [:realm_id])

    # 复合唯一索引：同一 Realm 内 group name 唯一
    drop unique_index(:groups, [:name])
    create unique_index(:groups, [:realm_id, :name])
  end
end
```

**更新 Schema**:
```elixir
# lib/synnovator/groups/group.ex
defmodule Synnovator.Groups.Group do
  schema "groups" do
    field :name, :string
    field :members, {:array, :binary_id}, default: []

    belongs_to :owner, Synnovator.Accounts.User
    belongs_to :realm, Synnovator.Realms.Realm  # ✅ 新增

    timestamps()
  end

  def changeset(group, attrs) do
    group
    |> cast(attrs, [:name, :owner_id, :realm_id, :members])  # ✅ 添加 realm_id
    |> validate_required([:name, :owner_id, :realm_id])     # ✅ realm_id 必填
    |> unique_constraint([:realm_id, :name])  # ✅ 更新唯一约束
  end
end
```

---

## 认证与授权

### 1. Realm 识别策略

#### 方式 A：子域名识别 (推荐)
```
https://company-a.syntrust.com  → realm_slug = "company-a"
https://company-b.syntrust.com  → realm_slug = "company-b"
https://app.syntrust.com        → realm_slug = "syntrust" (默认)
```

**实现**:
```elixir
# lib/synnovator_web/plugs/realm_resolver.ex
defmodule SynnovatorWeb.Plugs.RealmResolver do
  import Plug.Conn

  def init(opts), do: opts

  def call(conn, _opts) do
    realm_slug = extract_realm_slug(conn)
    assign(conn, :realm_slug, realm_slug)
  end

  defp extract_realm_slug(conn) do
    host = get_req_header(conn, "host") |> List.first()

    case String.split(host, ".") do
      [subdomain, "syntrust", "com"] when subdomain != "app" -> subdomain
      _ -> "syntrust"  # 默认 Realm
    end
  end
end
```

#### 方式 B：URL 参数识别
```
https://app.syntrust.com?realm=company-a
```

#### 方式 C：Token Claim 识别 (运行时)
```elixir
# access_token claims:
{
  "sub": "user-alice",
  "realm_id": "realm-company-a",
  "realm_slug": "company-a"
}
```

---

### 2. 中间件设计

```elixir
# lib/synnovator_web/plugs/realm_context.ex
defmodule SynnovatorWeb.Plugs.RealmContext do
  @moduledoc """
  Realm 上下文中间件

  职责：
  1. 从 Token 提取 realm_id
  2. 查询 Realm 信息
  3. 验证用户的 Realm Membership
  4. 注入 conn.assigns.current_realm
  """

  import Plug.Conn
  alias Synnovator.Realms
  require Logger

  def init(opts), do: opts

  def call(conn, _opts) do
    with {:ok, realm_id} <- extract_realm_id(conn),
         {:ok, realm} <- Realms.get_realm(realm_id),
         {:ok, membership} <- verify_membership(conn.assigns.current_user, realm) do
      conn
      |> assign(:current_realm, realm)
      |> assign(:realm_membership, membership)
    else
      {:error, :no_realm_id} ->
        # 允许访问，但没有 Realm 上下文（全局接口）
        conn

      {:error, :realm_not_found} ->
        conn
        |> put_status(:not_found)
        |> Phoenix.Controller.json(%{error: "Realm not found"})
        |> halt()

      {:error, :not_a_member} ->
        conn
        |> put_status(:forbidden)
        |> Phoenix.Controller.json(%{error: "You are not a member of this realm"})
        |> halt()
    end
  end

  defp extract_realm_id(conn) do
    # 1. 优先从 Token claims 提取
    case get_in(conn.assigns, [:token_claims, "realm_id"]) do
      nil ->
        # 2. 从 URL 参数提取
        case conn.params["realm"] do
          nil -> {:error, :no_realm_id}
          realm_slug -> Realms.get_realm_id_by_slug(realm_slug)
        end
      realm_id ->
        {:ok, realm_id}
    end
  end

  defp verify_membership(nil, _realm), do: {:error, :not_authenticated}
  defp verify_membership(user, realm) do
    case Realms.get_membership(realm.id, user.id) do
      nil -> {:error, :not_a_member}
      membership -> {:ok, membership}
    end
  end
end
```

---

### 3. 权限控制

#### Realm 级别权限

```elixir
defmodule Synnovator.Realms.Authorization do
  @moduledoc """
  Realm 级别权限控制
  """

  @doc """
  检查用户在 Realm 中的权限
  """
  def can?(user, action, realm) do
    membership = get_membership(user, realm)

    case {action, membership.role} do
      # Owner 可以做任何事
      {_, "owner"} -> true

      # Admin 权限
      {:manage_members, "admin"} -> true
      {:update_realm, "admin"} -> true
      {:delete_group, "admin"} -> true

      # Member 权限
      {:create_group, role} when role in ["member", "admin", "owner"] -> true
      {:view_content, role} when role in ["member", "admin", "owner"] -> true

      # Guest 权限
      {:view_content, "guest"} -> true

      # 默认拒绝
      _ -> false
    end
  end
end
```

---

## 实现方案

### Phase 1: 基础设施 (Week 1-2)

#### 1.1 数据库迁移

```bash
# 创建迁移
mix ecto.gen.migration create_realms
mix ecto.gen.migration create_realm_memberships
mix ecto.gen.migration add_realm_id_to_groups
mix ecto.gen.migration add_realm_id_to_contents

# 执行迁移
mix ecto.migrate
```

#### 1.2 Schema 和 Context

```elixir
# lib/synnovator/realms.ex
defmodule Synnovator.Realms do
  @moduledoc """
  Realm 管理上下文
  """

  import Ecto.Query
  alias Synnovator.Repo
  alias Synnovator.Realms.{Realm, RealmMembership}

  @doc "创建 Realm"
  def create_realm(attrs) do
    %Realm{}
    |> Realm.changeset(attrs)
    |> Repo.insert()
  end

  @doc "通过 slug 获取 Realm"
  def get_realm_by_slug(slug) do
    Repo.get_by(Realm, slug: slug)
  end

  @doc "添加成员到 Realm"
  def add_member(realm_id, user_id, role \\ "member", invited_by \\ nil) do
    %RealmMembership{}
    |> RealmMembership.changeset(%{
      realm_id: realm_id,
      user_id: user_id,
      role: role,
      invited_by: invited_by
    })
    |> Repo.insert()
  end

  @doc "获取用户的 Realm 成员关系"
  def get_membership(realm_id, user_id) do
    Repo.get_by(RealmMembership, realm_id: realm_id, user_id: user_id)
  end

  @doc "列出用户所属的所有 Realms"
  def list_user_realms(user_id) do
    from(r in Realm,
      join: m in RealmMembership,
      on: m.realm_id == r.id,
      where: m.user_id == ^user_id,
      select: {r, m}
    )
    |> Repo.all()
  end
end
```

---

### Phase 2: 查询层改造 (Week 3)

#### 2.1 Realm-Scoped Query 辅助模块

```elixir
# lib/synnovator/realms/realm_query.ex
defmodule Synnovator.Realms.RealmQuery do
  @moduledoc """
  Realm 作用域查询辅助模块

  自动为查询添加 realm_id 过滤
  """

  import Ecto.Query

  @doc """
  为查询添加 Realm 过滤

  ## Examples

      iex> from(g in Group) |> scope_to_realm("realm-123") |> Repo.all()
      [%Group{realm_id: "realm-123", ...}]
  """
  def scope_to_realm(query, realm_id) when is_binary(realm_id) do
    where(query, [r], r.realm_id == ^realm_id)
  end

  def scope_to_realm(query, %{id: realm_id}) do
    scope_to_realm(query, realm_id)
  end

  @doc """
  验证资源是否属于指定 Realm
  """
  def belongs_to_realm?(resource, realm_id) do
    resource.realm_id == realm_id
  end
end
```

#### 2.2 更新 Context 查询

```elixir
# lib/synnovator/groups.ex
defmodule Synnovator.Groups do
  import Synnovator.Realms.RealmQuery  # ✅ 引入

  @doc "列出 Realm 内的所有 Groups"
  def list_groups(realm_id) do
    from(g in Group)
    |> scope_to_realm(realm_id)  # ✅ 自动过滤
    |> Repo.all()
  end

  @doc "创建 Group"
  def create_group(attrs, realm_id) do
    %Group{}
    |> Group.changeset(Map.put(attrs, :realm_id, realm_id))  # ✅ 自动注入
    |> Repo.insert()
  end

  @doc "获取 Group（带 Realm 验证）"
  def get_group(id, realm_id) do
    from(g in Group, where: g.id == ^id)
    |> scope_to_realm(realm_id)  # ✅ 验证所属 Realm
    |> Repo.one()
  end
end
```

---

### Phase 3: API 层集成 (Week 4)

#### 3.1 路由设计

```elixir
# lib/synnovator_web/router.ex
defmodule SynnovatorWeb.Router do
  use SynnovatorWeb, :router

  pipeline :api do
    plug :accepts, ["json"]
  end

  pipeline :authenticated do
    plug SynnovatorWeb.Plugs.TokenAuth  # 验证 Token
  end

  pipeline :realm_context do
    plug SynnovatorWeb.Plugs.RealmContext  # 注入 Realm 上下文
  end

  scope "/api/v2", SynnovatorWeb.API.V2 do
    pipe_through [:api, :authenticated, :realm_context]

    # Realm 管理
    resources "/realms", RealmController, only: [:index, :show]
    post "/realms/:realm_id/join", RealmController, :join
    delete "/realms/:realm_id/leave", RealmController, :leave

    # Realm 作用域资源
    resources "/groups", GroupController
    resources "/contents", ContentController
  end
end
```

#### 3.2 Controller 改造

```elixir
# lib/synnovator_web/controllers/api/v2/group_controller.ex
defmodule SynnovatorWeb.API.V2.GroupController do
  use SynnovatorWeb, :controller
  alias Synnovator.Groups

  @doc "列出当前 Realm 的所有 Groups"
  def index(conn, _params) do
    realm = conn.assigns.current_realm  # ✅ 从中间件获取
    groups = Groups.list_groups(realm.id)

    json(conn, %{data: groups})
  end

  @doc "创建 Group"
  def create(conn, %{"group" => group_params}) do
    realm = conn.assigns.current_realm  # ✅ 自动使用当前 Realm

    case Groups.create_group(group_params, realm.id) do
      {:ok, group} ->
        conn
        |> put_status(:created)
        |> json(%{data: group})

      {:error, changeset} ->
        conn
        |> put_status(:unprocessable_entity)
        |> json(%{errors: translate_errors(changeset)})
    end
  end
end
```

---

### Phase 4: 前端集成 (Week 5)

#### 4.1 Realm 选择器

```jsx
// src/components/RealmSelector.jsx
import React, { useEffect, useState } from 'react';
import { Select } from 'antd';
import { useNavigate } from 'react-router-dom';

export const RealmSelector = () => {
  const [realms, setRealms] = useState([]);
  const [currentRealm, setCurrentRealm] = useState(null);
  const navigate = useNavigate();

  useEffect(() => {
    // 获取用户所属的所有 Realms
    fetch('/api/v2/user/realms')
      .then(res => res.json())
      .then(data => {
        setRealms(data.realms);
        setCurrentRealm(data.current_realm);
      });
  }, []);

  const handleRealmChange = (realmSlug) => {
    // 切换 Realm（重新登录以获取新的 Token）
    window.location.href = `/auth/switch-realm?realm=${realmSlug}`;
  };

  return (
    <Select
      value={currentRealm?.slug}
      onChange={handleRealmChange}
      options={realms.map(r => ({
        label: r.name,
        value: r.slug
      }))}
    />
  );
};
```

#### 4.2 OAuth2 登录集成

```javascript
// src/services/oauth2Service.js
export async function initiateOAuth2Login(returnUrl = '/', realmSlug = null) {
  // 1. 生成 PKCE
  const codeVerifier = generateRandomString(64)
  const codeChallenge = await generateCodeChallenge(codeVerifier)
  const state = generateRandomString(32)

  // 2. 保存到 sessionStorage
  sessionStorage.setItem('oauth_code_verifier', codeVerifier)
  sessionStorage.setItem('oauth_state', state)
  sessionStorage.setItem('oauth_return_url', returnUrl)

  // ✅ 3. 保存 Realm 信息到 state
  const stateData = {
    random: state,
    realm_slug: realmSlug || extractRealmFromDomain(),  // 从域名提取
    return_url: returnUrl
  }
  const encodedState = btoa(JSON.stringify(stateData))

  // 4. 跳转到 Hydra
  const params = new URLSearchParams({
    client_id: 'synnovator-web',
    redirect_uri: 'http://localhost:3000/callback',
    response_type: 'code',
    scope: 'openid profile email offline',
    state: encodedState,  // ✅ 包含 realm_slug
    code_challenge: codeChallenge,
    code_challenge_method: 'S256'
  })

  window.location.href = `${HYDRA_URL}/oauth2/auth?${params}`
}

function extractRealmFromDomain() {
  const host = window.location.hostname
  const parts = host.split('.')

  if (parts.length >= 3 && parts[0] !== 'app') {
    return parts[0]  // 子域名即 realm_slug
  }

  return 'syntrust'  // 默认 Realm
}
```

---

## API 设计

### 1. Realm 管理 API

#### 列出用户所属的 Realms
```http
GET /api/v2/user/realms
Authorization: Bearer <access_token>

Response:
{
  "realms": [
    {
      "id": "realm-123",
      "slug": "syntrust",
      "name": "SynTrust 主站",
      "role": "admin",
      "joined_at": "2025-01-01T00:00:00Z"
    },
    {
      "id": "realm-456",
      "slug": "company-a",
      "name": "Company A",
      "role": "member",
      "joined_at": "2025-06-01T00:00:00Z"
    }
  ],
  "current_realm": {
    "id": "realm-123",
    "slug": "syntrust",
    "name": "SynTrust 主站"
  }
}
```

#### 获取 Realm 详情
```http
GET /api/v2/realms/:realm_id
Authorization: Bearer <access_token>

Response:
{
  "data": {
    "id": "realm-123",
    "slug": "syntrust",
    "name": "SynTrust 主站",
    "domain": "app.syntrust.com",
    "config": {
      "branding": {
        "logo_url": "https://cdn.syntrust.com/logo.png",
        "primary_color": "#2A703C"
      }
    },
    "stats": {
      "members_count": 1250,
      "groups_count": 156,
      "contents_count": 8945
    }
  }
}
```

#### 加入 Realm（通过邀请码）
```http
POST /api/v2/realms/join
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "invitation_code": "ABC123XYZ"
}

Response:
{
  "data": {
    "realm": { ... },
    "membership": {
      "role": "member",
      "joined_at": "2025-12-01T10:00:00Z"
    }
  }
}
```

---

### 2. Realm-Scoped 资源 API

所有资源 API 自动使用当前 Realm 上下文：

```http
# 列出当前 Realm 的 Groups
GET /api/v2/groups
Authorization: Bearer <access_token (含 realm_id claim)>

# 创建 Group（自动关联到当前 Realm）
POST /api/v2/groups
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "name": "Engineering Team"
  // realm_id 自动注入，无需手动传递
}
```

---

## 迁移策略

### 数据迁移方案

#### Step 1: 创建默认 Realm

```elixir
# priv/repo/seeds/create_default_realm.exs
alias Synnovator.Repo
alias Synnovator.Realms.Realm

# 创建默认 Realm
{:ok, default_realm} = %Realm{}
|> Realm.changeset(%{
  slug: "syntrust",
  name: "SynTrust 主站",
  domain: "app.syntrust.com",
  status: "active"
})
|> Repo.insert()

IO.puts("✅ Default Realm created: #{default_realm.id}")
```

#### Step 2: 迁移现有用户到默认 Realm

```elixir
# priv/repo/seeds/migrate_users_to_default_realm.exs
alias Synnovator.Repo
alias Synnovator.Realms.{Realm, RealmMembership}
alias Synnovator.Accounts.User

default_realm = Repo.get_by!(Realm, slug: "syntrust")

# 为所有现有用户创建成员关系
Repo.all(User)
|> Enum.each(fn user ->
  %RealmMembership{}
  |> RealmMembership.changeset(%{
    realm_id: default_realm.id,
    user_id: user.id,
    role: "member",  # 或根据现有 role 字段决定
    joined_at: user.inserted_at
  })
  |> Repo.insert()

  IO.puts("✅ Migrated user #{user.username} to default Realm")
end)
```

#### Step 3: 迁移现有 Groups 到默认 Realm

```elixir
# priv/repo/seeds/migrate_groups_to_default_realm.exs
alias Synnovator.Repo
alias Synnovator.Realms.Realm
alias Synnovator.Groups.Group

default_realm = Repo.get_by!(Realm, slug: "syntrust")

# 更新所有 Groups 的 realm_id
from(g in Group, where: is_nil(g.realm_id))
|> Repo.update_all(set: [realm_id: default_realm.id])

IO.puts("✅ All groups migrated to default Realm")
```

---

## 安全考虑

### 1. 防止跨 Realm 数据访问

```elixir
# ❌ 错误示例：没有 Realm 过滤
def get_group(id) do
  Repo.get(Group, id)  # 可能访问其他 Realm 的 Group
end

# ✅ 正确示例：带 Realm 验证
def get_group(id, realm_id) do
  from(g in Group, where: g.id == ^id)
  |> RealmQuery.scope_to_realm(realm_id)
  |> Repo.one()
end
```

### 2. Token Realm Binding

确保 access_token 中的 realm_id claim 无法被篡改：

```elixir
# Backend OAuth Callback 处理
def oauth_callback(conn, %{"code" => code, "state" => state_param}) do
  # 1. 解码 state，获取 realm_slug
  {:ok, state} = Base.decode64(state_param)
  %{"realm_slug" => realm_slug} = Jason.decode!(state)

  # 2. 验证 Realm 存在
  realm = Realms.get_realm_by_slug!(realm_slug)

  # 3. 交换 Token
  {:ok, token_response} = HydraClient.exchange_token(code, code_verifier)

  # 4. 获取用户信息
  {:ok, userinfo} = HydraClient.get_userinfo(token_response.access_token)
  {:ok, user} = UserMapper.load_or_create(userinfo)

  # 5. ✅ 验证用户是否属于该 Realm
  case Realms.get_membership(realm.id, user.id) do
    nil ->
      # 用户不属于该 Realm，拒绝访问
      {:error, :not_a_member}

    membership ->
      # ✅ 用户属于该 Realm
      # 6. 注入 realm_id 到 Token claims (通过 Hydra session)
      # 或存储到数据库，中间件读取
      {:ok, %{user: user, realm: realm, membership: membership}}
  end
end
```

---

## 性能优化

### 1. 数据库索引

```sql
-- Realms 表
CREATE UNIQUE INDEX idx_realms_slug ON realms(slug);
CREATE UNIQUE INDEX idx_realms_domain ON realms(domain) WHERE domain IS NOT NULL;
CREATE INDEX idx_realms_status ON realms(status);

-- Realm Memberships 表
CREATE UNIQUE INDEX idx_memberships_realm_user ON realm_memberships(realm_id, user_id);
CREATE INDEX idx_memberships_user ON realm_memberships(user_id);
CREATE INDEX idx_memberships_role ON realm_memberships(role);

-- Groups 表
CREATE INDEX idx_groups_realm ON groups(realm_id);
CREATE UNIQUE INDEX idx_groups_realm_name ON groups(realm_id, name);

-- Contents 表
CREATE INDEX idx_contents_realm ON contents(realm_id);
```

### 2. 查询优化

```elixir
# ✅ 使用复合索引
from(g in Group, where: g.realm_id == ^realm_id and g.name == ^name)
# 命中索引: idx_groups_realm_name

# ✅ 预加载关联
from(g in Group)
|> scope_to_realm(realm_id)
|> preload(:owner)
|> Repo.all()
```

### 3. 缓存策略

```elixir
# 缓存 Realm 配置（很少变更）
def get_realm_with_cache(realm_id) do
  Cachex.fetch(:realms_cache, realm_id, fn ->
    case Repo.get(Realm, realm_id) do
      nil -> {:ignore, nil}
      realm -> {:commit, realm, ttl: :timer.hours(1)}
    end
  end)
end
```

---

## 最佳实践

### 1. 总是使用 Realm Context

```elixir
# ❌ 不推荐：全局查询
Groups.list_all_groups()

# ✅ 推荐：Realm 作用域查询
Groups.list_groups(current_realm.id)
```

### 2. 显式传递 Realm ID

```elixir
# ✅ 在 Context 函数中显式要求 realm_id
def create_group(attrs, realm_id) do
  attrs
  |> Map.put(:realm_id, realm_id)
  |> do_create_group()
end
```

### 3. 使用中间件自动注入

```elixir
# ✅ 在 Controller 中使用中间件注入的 current_realm
def index(conn, _params) do
  realm = conn.assigns.current_realm
  groups = Groups.list_groups(realm.id)
  # ...
end
```

---

## 附录

### A. 完整迁移清单

- [ ] 创建 `realms` 表
- [ ] 创建 `realm_memberships` 表
- [ ] 为 `groups` 表添加 `realm_id`
- [ ] 为 `contents` 表添加 `realm_id`
- [ ] 创建默认 Realm (syntrust)
- [ ] 迁移现有用户到默认 Realm
- [ ] 迁移现有 Groups 到默认 Realm
- [ ] 迁移现有 Contents 到默认 Realm
- [ ] 更新所有查询添加 Realm 过滤
- [ ] 实现 RealmContext 中间件
- [ ] 更新 OAuth2 回调处理
- [ ] 前端集成 Realm 选择器
- [ ] 测试跨 Realm 访问控制
- [ ] 性能测试和优化
- [ ] 文档更新

---

**文档维护**: Synnovator Team
**创建日期**: 2025-12-01
**版本**: v1.0.0
