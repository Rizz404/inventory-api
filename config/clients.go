package config

import (
	"github.com/Rizz404/inventory-api/config/client"
	"github.com/Rizz404/inventory-api/internal/client/cloudinary"
	"github.com/Rizz404/inventory-api/internal/client/fcm"
	"github.com/Rizz404/inventory-api/internal/client/gtranslate"
	"github.com/Rizz404/inventory-api/internal/client/smtp"
)

// Clients holds all external service clients
type Clients struct {
	Cloudinary *cloudinary.Client
	FCM        *fcm.Client
	SMTP       *smtp.Client
	Translator *gtranslate.Client
}

// InitializeClients initializes all external service clients
func InitializeClients() *Clients {
	return &Clients{
		Cloudinary: client.InitCloudinary(),
		FCM:        client.InitFCM(),
		SMTP:       client.InitSMTP(),
		Translator: client.InitGTranslate(),
	}
}

// Optional converts a client pointer to interface I, keeping a nil pointer as a nil interface.
// A typed nil stored in an interface is non-nil and would bypass the services' `!= nil` guards.
func Optional[I any, P comparable](p P) I {
	var zero P
	if p == zero {
		var none I
		return none
	}
	return any(p).(I)
}
