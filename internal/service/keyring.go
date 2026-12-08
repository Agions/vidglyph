package service

import (
	"sync"

	"github.com/zalando/go-keyring"
)

const keyringServiceName = "com.agions.vidglyph.desktop"

// KeyringService stores API keys in the OS keychain with in-memory fallback.
type KeyringService struct {
	mu       sync.RWMutex
	fallback map[string]string
}

// NewKeyringService creates a KeyringService instance.
func NewKeyringService() *KeyringService {
	return &KeyringService{
		fallback: make(map[string]string),
	}
}

// SaveSecureCredential stores a credential in the OS keyring.
func (k *KeyringService) SaveSecureCredential(key string, value string) error {
	if err := keyring.Set(keyringServiceName, key, value); err == nil {
		return nil
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.fallback[key] = value
	return nil
}

// GetSecureCredential retrieves a credential from the OS keyring.
func (k *KeyringService) GetSecureCredential(key string) (string, error) {
	if val, err := keyring.Get(keyringServiceName, key); err == nil {
		return val, nil
	}
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.fallback[key], nil
}

// DeleteSecureCredential removes a credential from the OS keyring.
func (k *KeyringService) DeleteSecureCredential(key string) error {
	_ = keyring.Delete(keyringServiceName, key)
	k.mu.Lock()
	defer k.mu.Unlock()
	delete(k.fallback, key)
	return nil
}
