package app

import (
	"fmt"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/admin"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/catalog"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/providerops"
)

func registerMutationOperationHandlers(dispatcher *providerops.Dispatcher, catalogService *catalog.Service,
	adminService *admin.Service) error {
	adminWorker, err := admin.NewMutationWorker(adminService)
	if err != nil {
		return err
	}
	registrations := []struct {
		kind    string
		handler providerops.Handler
	}{
		{providerops.KindSubscriptionRevoke, catalogService},
		{providerops.KindOutboxRetry, adminWorker},
		{providerops.KindPaymentRefund, adminWorker},
	}
	for _, registration := range registrations {
		if err := dispatcher.Register(registration.kind, registration.handler); err != nil {
			return fmt.Errorf("register %s operation: %w", registration.kind, err)
		}
	}
	return nil
}
