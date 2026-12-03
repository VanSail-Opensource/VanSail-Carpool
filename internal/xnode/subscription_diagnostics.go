package xnode

import (
	"context"
	"errors"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/subscription"
)

type SubscriptionFormatDiagnostic struct {
	Code              string `json:"code"`
	ExcludedEndpoints int    `json:"excludedEndpoints"`
}

func (s *Service) projectSubscriptionFormats(ctx context.Context, owner string, proxies []subscription.Proxy, result *SubscriptionMetadata) error {
	config, err := s.SubscriptionTemplates(ctx)
	if err != nil {
		return err
	}
	result.Formats = map[string]bool{}
	result.FormatDiagnostics = map[string]SubscriptionFormatDiagnostic{}
	for _, format := range []string{"base64", "native", "xray", "sing-box", "clash", "stash"} {
		_, excluded, _ := subscription.CompatibleProxies(format, proxies)
		_, err := renderSubscriptionSelection(config, owner, SubscriptionSelection{Format: format}, proxies)
		result.Formats[format] = err == nil && result.Active
		code := ""
		if err != nil && config.Formats[format] && result.Active {
			code = "SUBSCRIPTION_FORMAT_RENDER_FAILED"
			var policy *PolicyError
			if errors.As(err, &policy) {
				code = policy.Code
			}
		} else if excluded > 0 && config.Formats[format] && result.Active {
			code = "SUBSCRIPTION_ENDPOINTS_EXCLUDED"
		}
		if code != "" {
			result.FormatDiagnostics[format] = SubscriptionFormatDiagnostic{Code: code, ExcludedEndpoints: excluded}
		}
	}
	result.TemplateOptions = config.memberTemplateOptions(result.Formats)
	return nil
}

// SubscriptionTemplateOption identifies a published client document without
// exposing its contents, User-Agent rules or other owners' assignments.
type SubscriptionTemplateOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (config SubscriptionTemplateConfig) memberTemplateOptions(formats map[string]bool) map[string][]SubscriptionTemplateOption {
	options := map[string][]SubscriptionTemplateOption{}
	for _, item := range config.Templates {
		if item.MemberSelectable && templateFormat(item.Format) && formats[item.Format] {
			options[item.Format] = append(options[item.Format], SubscriptionTemplateOption{ID: item.ID, Name: item.Name})
		}
	}
	return options
}

func selectMemberSubscription(config SubscriptionTemplateConfig, format, agent, templateID string) (SubscriptionSelection, error) {
	selection, err := SelectSubscription(config, format, agent)
	if err != nil || templateID == "" {
		return selection, err
	}
	if templateFormat(format) {
		for _, item := range config.Templates {
			if item.ID == templateID && item.Format == format && item.MemberSelectable {
				selection.TemplateID = item.ID
				return selection, nil
			}
		}
	}
	return SubscriptionSelection{}, ErrInvalid
}
