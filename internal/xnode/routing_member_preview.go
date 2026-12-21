package xnode

import (
	"context"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/routingmatch"
)

func (s *Service) PreviewOwnedRouting(ctx context.Context, user string, choices []RoutingChoice) ([]routingmatch.Path, error) {
	if err := requireHumanMember(ctx); err != nil {
		return nil, err
	}
	identity, err := s.repo.XNodeIdentityByUser(ctx, user)
	if err != nil {
		return nil, err
	}
	in, err := s.routingInput(ctx, identity, choices)
	if err != nil {
		return nil, err
	}
	paths, err := in.graph.Paths()
	if err != nil {
		return nil, err
	}
	return in.publicPaths(paths), nil
}
