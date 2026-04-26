package npd

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/denisbrodbeck/machineid"
)

const (
	sourceType   = "WEB"
	appVersion   = "1.0.0"
	deviceIDLen  = 21
	defaultAppID = "npd-go-client"
)

// DeviceInfo описывает устройство клиента, отправляемое в API при
// авторизации и обновлении токенов.
type DeviceInfo struct {
	SourceType     string      `json:"sourceType"`
	SourceDeviceID string      `json:"sourceDeviceId"`
	AppVersion     string      `json:"appVersion"`
	MetaDetails    MetaDetails `json:"metaDetails"`
}

// MetaDetails — мета-информация устройства (например, UserAgent).
type MetaDetails struct {
	UserAgent string `json:"userAgent"`
}

// NewDeviceInfo создаёт DeviceInfo с заданным идентификатором устройства.
// Если deviceID пустой — будет сгенерирован стабильный идентификатор на
// основе machineid с фолбэком на криптослучайный.
func NewDeviceInfo(deviceID string) *DeviceInfo {
	if deviceID == "" {
		deviceID = GenerateDeviceID()
	}
	return &DeviceInfo{
		SourceType:     sourceType,
		SourceDeviceID: deviceID,
		AppVersion:     appVersion,
		MetaDetails:    MetaDetails{UserAgent: defaultUserAgent},
	}
}

// GenerateDeviceID возвращает стабильный для текущей машины DeviceID.
// При невозможности получить machineid возвращается случайный hex-id.
func GenerateDeviceID() string {
	id, err := machineid.ProtectedID(defaultAppID)
	if err != nil || id == "" {
		return randomDeviceID()
	}
	if len(id) > deviceIDLen {
		return id[:deviceIDLen]
	}
	return id
}

func randomDeviceID() string {
	b := make([]byte, deviceIDLen)
	if _, err := rand.Read(b); err != nil {
		// крайне маловероятно; вернём фиксированный фолбэк.
		return "npd-fallback-deviceid"
	}
	return hex.EncodeToString(b)[:deviceIDLen]
}
