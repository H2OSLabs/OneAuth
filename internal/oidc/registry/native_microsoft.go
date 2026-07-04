package registry

func init() {
	Register(TypeMeta{
		Type:          "microsoft",
		DisplayName:   "Microsoft",
		DisplayNameEN: "Microsoft",
		Group:         GroupNative,
		KratosVersion: "v25.4.0",
		LastSyncedAt:  "2026-05-09",
		DefaultMapper: "kratos/mappers/oidc.microsoft.jsonnet",
		Fields: []FieldSpec{
			{Name: "client_id", Label: "Client ID", LabelEN: "Client ID", Type: "string", Required: true,
				Help: "Azure AD 应用 ID", HelpEN: "Azure AD application (client) ID"},
			{Name: "client_secret", Label: "Client Secret", LabelEN: "Client Secret", Type: "secret", Required: true, Sensitive: true},
			{Name: "microsoft_tenant", Label: "Microsoft Tenant", LabelEN: "Microsoft Tenant", Type: "string", Required: true,
				Default: "common",
				Help: "common / organizations / consumers / 或具体 tenant GUID",
				HelpEN: "common / organizations / consumers / or a specific tenant GUID"},
			{Name: "subject_source", Label: "Subject Source", LabelEN: "Subject Source", Type: "select",
				Options: []string{"userinfo", "me"}, Default: "userinfo",
				Help: "ID token 中 sub 字段的来源", HelpEN: "Source of the sub claim"},
			{Name: "scopes", Label: "Scopes", LabelEN: "Scopes", Type: "string", Default: "openid email profile"},
		},
	})
}
