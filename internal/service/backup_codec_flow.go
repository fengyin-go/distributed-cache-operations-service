package service

import "cacheservice/internal/store"

type BackupCodecFlow struct{ resolver store.BackupCodecResolver }

func NewBackupCodecFlow(resolver store.BackupCodecResolver) *BackupCodecFlow {
	return &BackupCodecFlow{resolver: resolver}
}

func (f *BackupCodecFlow) Resolve(key string) string {
	if f.resolver == nil {
		return "unavailable"
	}
	return f.resolver.Resolve(key)
}
