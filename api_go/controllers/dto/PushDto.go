package dto

// PushKeyDto is what a browser needs to subscribe to push notifications.
type PushKeyDto struct {
	PublicKey string `json:"publicKey"`
}

// PushSubscriptionPutDto is a browser's subscription with the choices for this device.
type PushSubscriptionPutDto struct {
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
	// Language of the texts, "de" or "en".
	Language string `json:"language"`
	Events   bool   `json:"events"`
	Messages bool   `json:"messages"`
}

// PushSubscriptionDto names a stored subscription, to remove it later.
type PushSubscriptionDto struct {
	ID string `json:"id"`
}
