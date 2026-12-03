package app

import (
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/accounts"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/database"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/outbox"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

func registerAccountPurge(worker *outbox.Worker, store *database.Store, native *xnode.Service) error {
	return worker.Register(accounts.PurgeJob, &accounts.PurgeWorker{Repository: store, Native: native})
}
