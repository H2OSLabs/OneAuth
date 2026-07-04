package registry

func init() {
	Register(TypeMeta{
		Type: "linkedin", DisplayName: "LinkedIn (Legacy — 已弃用,推荐 linkedin_v2)", DisplayNameEN: "LinkedIn (Legacy — deprecated, use linkedin_v2)",
		Group: GroupNative, KratosVersion: "v25.4.0", LastSyncedAt: "2026-05-09",
		DefaultMapper: "kratos/mappers/oidc.linkedin.jsonnet",
		Fields: []FieldSpec{
			{Name: "client_id", Label: "Client ID", LabelEN: "Client ID", Type: "string", Required: true},
			{Name: "client_secret", Label: "Client Secret", LabelEN: "Client Secret", Type: "secret", Required: true, Sensitive: true},
			{Name: "scopes", Label: "Scopes", LabelEN: "Scopes", Type: "string", Default: "r_emailaddress r_liteprofile"},
		},
	})
}
