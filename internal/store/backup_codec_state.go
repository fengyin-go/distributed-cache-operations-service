package store

type BackupCodecResolver interface {
	Resolve(string) string
}

type backup_codecResolver struct{ prefix string }

func (r *backup_codecResolver) Resolve(key string) string {
	return r.prefix + key
}

func NewBackupCodecResolver(enabled bool) BackupCodecResolver {
	var resolver *backup_codecResolver
	if enabled {
		resolver = &backup_codecResolver{prefix: "ready:"}
	}
	return resolver
}
