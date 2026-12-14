package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"
)

const configFileName = "config.json"

// CanvasConfig for runtime
type CanvasConfig struct {
	Domain      string
	Token       string
	PollMinutes int
}

// Verify credentials (for Canvas sync)
func (c CanvasConfig) HasCredentials() bool {
	return strings.TrimSpace(c.Domain) != "" && strings.TrimSpace(c.Token) != ""
}

func (c CanvasConfig) PollInterval() time.Duration {
	if c.PollMinutes <= 0 {
		return 5 * time.Minute
	}
	return time.Duration(c.PollMinutes) * time.Minute
}

type storedConfig struct {
	CanvasDomain string `json:"canvas_domain"`
	TokenEnc     string `json:"canvas_token_enc"`
	PollMinutes  int    `json:"poll_minutes"`
}

// UnreadableConfigError means config.json exists but can't be used: its JSON
// can't be decoded, or its token can't be decrypted on this computer (for
// example after the host name changed). VIO keeps running and asks the user
// to enter the token again; the file is left as it is until they save.
type UnreadableConfigError struct {
	// TokenOnly is true when the JSON was fine and only the token failed, so
	// the returned config still holds the domain and poll minutes.
	TokenOnly bool
	Err       error
}

func (e *UnreadableConfigError) Error() string {
	if e.TokenOnly {
		return "canvas token can't be read on this computer: " + e.Err.Error()
	}
	return "canvas config file can't be read: " + e.Err.Error()
}

func (e *UnreadableConfigError) Unwrap() error { return e.Err }

// IsUnreadableConfig reports whether err is (or wraps) an UnreadableConfigError.
func IsUnreadableConfig(err error) bool {
	var target *UnreadableConfigError
	return errors.As(err, &target)
}

// LoadCanvasConfig loads config.json and decrypts the token. The bool reports
// whether the file exists. When the file exists but can't be used, the error
// is an *UnreadableConfigError and the config holds whatever could be read.
func LoadCanvasConfig() (CanvasConfig, bool, error) {
	path, err := configFilePath()
	if err != nil {
		return CanvasConfig{}, false, err
	}
	return loadCanvasConfigFrom(path, machineSecret)
}

func loadCanvasConfigFrom(path string, secret func() ([]byte, error)) (CanvasConfig, bool, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return CanvasConfig{}, false, nil
		}
		return CanvasConfig{}, false, fmt.Errorf("read config file: %w", err)
	}

	var stored storedConfig
	if err := json.Unmarshal(bytes, &stored); err != nil {
		// Don't wrap the JSON error: its text can quote parts of the file
		return CanvasConfig{}, true, &UnreadableConfigError{Err: errors.New("config.json is not valid JSON")}
	}

	cfg := CanvasConfig{
		Domain:      strings.TrimSpace(stored.CanvasDomain),
		PollMinutes: stored.PollMinutes,
	}
	if cfg.PollMinutes <= 0 {
		cfg.PollMinutes = 5
	}

	token, err := decryptString(stored.TokenEnc, secret)
	if err != nil {
		return cfg, true, &UnreadableConfigError{TokenOnly: true, Err: err}
	}
	cfg.Token = token

	return cfg, true, nil
}

// Encrypt and save Canvas config
func SaveCanvasConfig(cfg CanvasConfig) error {
	path, err := configFilePath()
	if err != nil {
		return err
	}
	return saveCanvasConfigTo(path, cfg, machineSecret)
}

func saveCanvasConfigTo(path string, cfg CanvasConfig, secret func() ([]byte, error)) error {

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create app config directory: %w", err)
	}

	encrypted, err := encryptString(strings.TrimSpace(cfg.Token), secret)
	if err != nil {
		return fmt.Errorf("encrypt canvas token: %w", err)
	}

	stored := storedConfig{
		CanvasDomain: strings.TrimSpace(cfg.Domain),
		TokenEnc:     encrypted,
		PollMinutes:  cfg.PollMinutes,
	}
	if stored.PollMinutes <= 0 {
		stored.PollMinutes = 5
	}

	bytes, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config file: %w", err)
	}

	if err := writeFileAtomic(path, bytes, 0o600); err != nil {
		return fmt.Errorf("write config file: %w", err)
	}

	return nil
}

func configFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config dir: %w", err)
	}

	return filepath.Join(configDir, appFolderName, configFileName), nil
}

// Get machine key
func machineSecret() ([]byte, error) {
	host, err := os.Hostname()
	if err != nil {
		return nil, fmt.Errorf("read hostname: %w", err)
	}

	usr, err := user.Current()
	if err != nil {
		return nil, fmt.Errorf("read current user: %w", err)
	}

	sum := sha256.Sum256([]byte("vio-canvas-config|" + usr.Username + "|" + host))
	return sum[:], nil
}

func encryptString(plain string, secret func() ([]byte, error)) (string, error) {
	key, err := secret()
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// decryptString's errors never include the token or the ciphertext.
func decryptString(enc string, secret func() ([]byte, error)) (string, error) {
	if strings.TrimSpace(enc) == "" {
		return "", nil
	}

	key, err := secret()
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	bytes, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", errors.New("token is not valid base64")
	}

	if len(bytes) < gcm.NonceSize() {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce := bytes[:gcm.NonceSize()]
	ciphertext := bytes[gcm.NonceSize():]

	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", errors.New("token was saved with a different key (another computer, user or host name?)")
	}

	return string(plain), nil
}
