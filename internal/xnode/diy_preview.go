package xnode

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/routingmatch"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/subscription"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

func (s *Service) PreviewOwnedDIY(ctx context.Context, user string, input DIYWrite) (DIYPreview, error) {
	if err := requireHumanMember(ctx); err != nil {
		return DIYPreview{}, err
	}
	proxies, err := s.diyProxies(ctx, user)
	if err != nil {
		return DIYPreview{}, err
	}
	input.Overrides = subscription.ActiveTuningFor(input.Overrides, proxies)
	result := DIYPreview{FieldErrors: subscription.ValidateTuning(input.Overrides), Paths: []routingmatch.Path{}}
	if input.SettingsRevision < 0 || input.RoutingRevision < 0 || input.SettingsRevision >= 9007199254740991 {
		result.FieldErrors["revision"] = "invalid"
	}
	if input.SplitProfiles != nil && validateSplitProfiles(*input.SplitProfiles, proxies) != nil {
		result.FieldErrors["splitProfiles"] = "splitInvalid"
	}
	_, next, settingsErr := s.diySettingsForWrite(ctx, user, input, proxies)
	if settingsErr != nil && !errors.Is(settingsErr, ErrInvalid) {
		return result, settingsErr
	}
	for i := range proxies {
		proxies[i].Tuning = &input.Overrides
	}
	if settingsErr == nil {
		proxies = appendSplitProxies(next.SplitProfiles, proxies)
	}
	result.Compatibility = subscription.TuningCompatibility(input.Overrides, proxies)
	if len(input.Choices) > 0 {
		paths, err := s.PreviewOwnedRouting(ctx, user, input.Choices)
		if err != nil {
			var diagnostic *routingmatch.Diagnostic
			var capErr *CapabilityError
			if errors.As(err, &diagnostic) {
				result.FieldErrors["routing"] = diagnostic.Code
			} else if errors.As(err, &capErr) && capErr.Capability == wire.WarpOutboundCapability {
				result.FieldErrors["routing"] = "routing_warp_unsupported"
			} else {
				result.FieldErrors["routing"] = "routing_endpoint_unavailable"
			}
		} else {
			result.Paths = paths
		}
	}
	if len(result.FieldErrors) == 0 {
		eligible, _, err := subscription.CompatibleProxies("xray", proxies)
		if err == nil {
			for _, proxy := range eligible {
				out, err := proxy.Outbound()
				if err != nil {
					result.FieldErrors["overrides"] = "xrayValidation"
					break
				}
				raw, err := json.Marshal(map[string]any{"inbounds": []any{}, "outbounds": []any{out}})
				if err != nil {
					return result, err
				}
				if validation := ValidateClientConfigurationDocument(raw); !validation.Valid {
					result.FieldErrors["overrides"] = "xrayValidation"
					break
				}
			}
		}
	}
	result.Valid = len(result.FieldErrors) == 0
	return result, nil
}
