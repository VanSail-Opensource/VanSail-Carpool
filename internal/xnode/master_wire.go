package xnode

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

type preparedWire struct {
	source         *compiledState
	config         wire.Config
	digest         string
	err            error
	routeAddresses map[string]bool
	routeSources   map[string]bool
}

// Called under syncMu. The candidate and negotiated hello capabilities are
// immutable for this peer. Controls are projected separately on each interval.
func preparePeerWire(peer *agentPeer, config wire.Config, capabilities []string) (*preparedWire, error) {
	if saved := peer.wireState; peer.compiled != nil && saved != nil && saved.source == peer.compiled {
		return saved, saved.err
	}
	p := &preparedWire{source: peer.compiled, config: firewallForCapabilities(config, capabilities)}
	p.config = ddnsForCapabilities(p.config, capabilities, peer.ddnsChanges)
	peer.wireState = p
	if p.err = configurationCapabilities(p.config, capabilities); p.err != nil {
		return p, p.err
	}
	if len(p.config.MemberOutbounds) > 0 {
		if p.source != nil {
			p.routeAddresses = p.source.routeAddresses
		}
		if p.routeAddresses == nil {
			var native any
			if p.err = json.Unmarshal(p.config.Xray, &native); p.err != nil {
				return p, p.err
			}
			p.routeAddresses = map[string]bool{}
			collectDDNSAddressReferences(native, p.routeAddresses)
			if p.source != nil {
				p.source.routeAddresses = p.routeAddresses
			}
		}
	}
	p.routeSources = map[string]bool{}
	for _, user := range p.config.Users {
		for _, credential := range user.TransitCredentials {
			p.routeSources[credential.SourceNodeID] = true
		}
	}
	// Copy just the slice whose scalar controls change. The validated document,
	// CIDRs and credential maps stay shared and immutable, avoiding JSON cloning.
	p.config.Users = slices.Clone(config.Users)
	for i := range p.config.Users {
		p.config.Users[i].BlockNew = false
	}
	raw, err := json.Marshal(p.config)
	if err != nil {
		p.err = ErrInvalid
		return p, p.err
	}
	if len(raw) > wire.MaxFrameBytes-1024 {
		if policy := p.config.Firewall.SourceGeoIP; policy != nil && !policy.Reference {
			p.err = &CapabilityError{Capability: "source_geoip_stream_v1"}
		} else {
			p.err = ErrInvalid
		}
		return p, p.err
	}
	hash := sha256.Sum256(raw)
	p.digest = hex.EncodeToString(hash[:])
	return p, nil
}

// PAYG participants are registered at account preparation. Other authorizations
// must verify their periods are still open even when a lease is being replayed
// as part of a new revision.
func trackPublicationPeriods(ctx context.Context, repo Repository, node string, users []wire.User) error {
	var periods []string
	for _, user := range users {
		if user.AccountingPeriod != "" && !isPAYGPeriod(user.AccountingPeriod) {
			periods = append(periods, user.AccountingPeriod)
		}
	}
	if len(periods) == 0 {
		return nil
	}
	if batch, ok := repo.(interface {
		TrackXNodePeriodNodes(context.Context, []string, string) error
	}); ok {
		return batch.TrackXNodePeriodNodes(ctx, periods, node)
	}
	for _, period := range periods {
		if err := repo.TrackXNodePeriodNode(ctx, period, node); err != nil {
			return err
		}
	}
	return nil
}
