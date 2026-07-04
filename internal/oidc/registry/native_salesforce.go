package registry

func init() {
	Register(TypeMeta{
		Type: "salesforce", DisplayName: "Salesforce", DisplayNameEN: "Salesforce",
		Group: GroupNative, KratosVersion: "v25.4.0", LastSyncedAt: "2026-05-09",
		DefaultMapper: "kratos/mappers/oidc.salesforce.jsonnet",
		Fields: []FieldSpec{
			{Name: "client_id", Label: "Consumer Key", LabelEN: "Consumer Key", Type: "string", Required: true},
			{Name: "client_secret", Label: "Consumer Secret", LabelEN: "Consumer Secret", Type: "secret", Required: true, Sensitive: true},
			{Name: "issuer_url", Label: "Issuer URL", LabelEN: "Issuer URL", Type: "url", Default: "https://login.salesforce.com",
				Help: "production 用默认值,sandbox 用 https://test.salesforce.com",
				HelpEN: "Use default for production, https://test.salesforce.com for sandbox"},
			{Name: "scopes", Label: "Scopes", LabelEN: "Scopes", Type: "string", Default: "openid email profile"},
		},
	})
}
