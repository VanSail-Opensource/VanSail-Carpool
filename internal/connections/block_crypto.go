package connections

import (
	"context"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/secret"
)

// TargetOpener opens a retained encrypted target within its owner and node scope.
type TargetOpener interface {
	OpenConnectionIPTarget(context.Context, secret.ConnectionIPTarget, secret.ConnectionIPOwnerLookup) ([]byte, error)
}

type connectionIPOwnerRepository interface {
	ConnectionIPOwnerAliases(context.Context, string) ([]secret.ConnectionIPOwnerAlias, error)
}

func openIPBlockTarget(ctx context.Context, repo any, opener TargetOpener, block IPBlockRecord) ([]byte, error) {
	var lookup secret.ConnectionIPOwnerLookup
	if ownerRepo, ok := repo.(connectionIPOwnerRepository); ok {
		lookup = ownerRepo.ConnectionIPOwnerAliases
	}
	return opener.OpenConnectionIPTarget(ctx, secret.ConnectionIPTarget{
		OwnerID: block.UserID, NodeID: block.NodeUUID, Digest: block.IPDigest, Ciphertext: block.SealedIP,
	}, lookup)
}
