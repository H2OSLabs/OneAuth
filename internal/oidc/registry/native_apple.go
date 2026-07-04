package registry

func init() {
	Register(TypeMeta{
		Type:          "apple",
		DisplayName:   "Apple",
		DisplayNameEN: "Apple",
		Group:         GroupNative,
		KratosVersion: "v25.4.0",
		LastSyncedAt:  "2026-05-09",
		DefaultMapper: "kratos/mappers/oidc.apple.jsonnet",
		Fields: []FieldSpec{
			{Name: "client_id", Label: "Services ID", LabelEN: "Services ID", Type: "string", Required: true,
				Help: "Apple Developer 后台的 Services ID", HelpEN: "Services ID from Apple Developer console"},
			{Name: "apple_team_id", Label: "Team ID", LabelEN: "Team ID", Type: "string", Required: true,
				Help: "10 字符 Apple Developer team ID", HelpEN: "10-character Apple Developer team ID"},
			{Name: "apple_key_id", Label: "Key ID", LabelEN: "Key ID", Type: "string", Required: true,
				Help: "10 字符 key identifier (.p8 文件的 ID)", HelpEN: "10-character key identifier (from .p8 file)"},
			{Name: "apple_private_key", Label: "Private Key (.p8)", LabelEN: "Private Key (.p8)", Type: "textarea", Required: true, Sensitive: true,
				Help: "完整粘贴 .p8 文件内容(含 -----BEGIN/END PRIVATE KEY----- 行)",
				HelpEN: "Paste the full .p8 file content including -----BEGIN/END PRIVATE KEY----- lines"},
			{Name: "scopes", Label: "Scopes", LabelEN: "Scopes", Type: "string", Default: "openid email"},
		},
	})
}
