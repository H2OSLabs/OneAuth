package registry

func init() {
	Register(TypeMeta{
		Type:          "generic",
		DisplayName:   "通用 OIDC",
		DisplayNameEN: "Generic OIDC",
		Group:         GroupNative,
		KratosVersion: "v25.4.0",
		LastSyncedAt:  "2026-05-09",
		DefaultMapper: "kratos/mappers/oidc.generic.jsonnet",
		Fields: []FieldSpec{
			{Name: "client_id", Label: "Client ID", LabelEN: "Client ID", Type: "string", Required: true},
			{Name: "client_secret", Label: "Client Secret", LabelEN: "Client Secret", Type: "secret", Required: true, Sensitive: true},
			{Name: "issuer_url", Label: "Issuer URL", LabelEN: "Issuer URL", Type: "url", Required: true,
				Help: "OIDC discovery 端点的根 URL,例如 https://your-idp.com 或 https://accounts.example.com/auth/realms/myrealm",
				HelpEN: "Root URL of the OIDC discovery endpoint, e.g. https://your-idp.com or https://accounts.example.com/auth/realms/myrealm"},
			{Name: "scopes", Label: "Scopes", LabelEN: "Scopes", Type: "string", Default: "openid email profile",
				Help: "空格分隔", HelpEN: "Space-separated"},
		},
	})
}
