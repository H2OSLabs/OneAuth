package registry

func init() {
	Register(TypeMeta{
		Type: "gitlab", DisplayName: "GitLab", DisplayNameEN: "GitLab",
		Group: GroupNative, KratosVersion: "v25.4.0", LastSyncedAt: "2026-05-09",
		DefaultMapper: "kratos/mappers/oidc.gitlab.jsonnet",
		Fields: []FieldSpec{
			{Name: "client_id", Label: "Client ID", LabelEN: "Client ID", Type: "string", Required: true},
			{Name: "client_secret", Label: "Client Secret", LabelEN: "Client Secret", Type: "secret", Required: true, Sensitive: true},
			{Name: "issuer_url", Label: "Issuer URL", LabelEN: "Issuer URL", Type: "url", Default: "https://gitlab.com",
				Help: "GitLab.com 用默认值,自建 GitLab 填实例地址",
				HelpEN: "Use default for gitlab.com, set to your instance URL for self-hosted"},
			{Name: "scopes", Label: "Scopes", LabelEN: "Scopes", Type: "string", Default: "openid email profile"},
		},
	})
}
