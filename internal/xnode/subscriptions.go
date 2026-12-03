package xnode

import (
	"context"
	"crypto/sha256"
	"net/url"
	"strings"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/subscription"
)

type SubscriptionMetadata struct {
	SubscriptionReadiness
	ResponseKind       string                                  `json:"responseKind,omitempty"`
	StatusCode         int                                     `json:"statusCode,omitempty"`
	ConnectionOptions  []subscription.TuningApplicability      `json:"connectionOptions,omitempty"`
	SelectedFormat     string                                  `json:"selectedFormat,omitempty"`
	SelectedTemplateID string                                  `json:"selectedTemplateId,omitempty"`
	SelectionSource    string                                  `json:"selectionSource,omitempty"`
	Username           string                                  `json:"username"`
	URL                string                                  `json:"url"`
	DownloadURL        string                                  `json:"downloadUrl"`
	UsedBytes          string                                  `json:"usedBytes"`
	LimitBytes         string                                  `json:"limitBytes"`
	ExpiresAt          *time.Time                              `json:"expiresAt"`
	Active             bool                                    `json:"active"`
	Incomplete         bool                                    `json:"incomplete"`
	Formats            map[string]bool                         `json:"formats"`
	TemplateOptions    map[string][]SubscriptionTemplateOption `json:"templateOptions,omitempty"`
	FormatDiagnostics  map[string]SubscriptionFormatDiagnostic `json:"formatDiagnostics,omitempty"`
}

func (s *Service) bearerIdentity(ctx context.Context, token string) (Identity, error) {
	if len(token) != 43 {
		return Identity{}, ErrNotFound
	}
	hash := sha256.Sum256([]byte(token))
	identity, err := s.repo.XNodeIdentityBySubscription(ctx, hash[:])
	if err != nil {
		return Identity{}, ErrNotFound
	}
	if identity.UserID == "" {
		access, err := s.ServiceAccess(ctx, identity)
		if err != nil || access == nil {
			return Identity{}, ErrNotFound
		}
	}
	return identity, nil
}
func (s *Service) BearerMetadata(ctx context.Context, token string) (SubscriptionMetadata, error) {
	identity, err := s.bearerIdentity(ctx, token)
	if err != nil {
		return SubscriptionMetadata{}, err
	}
	return s.subscriptionMetadata(ctx, identity)
}
func (s *Service) OwnedSubscription(ctx context.Context, user string) (SubscriptionMetadata, error) {
	identity, err := s.repo.XNodeIdentityByUser(ctx, user)
	if err != nil {
		return SubscriptionMetadata{}, err
	}
	return s.subscriptionMetadata(ctx, identity)
}
func (s *Service) memberSubscriptionHeader(ctx context.Context, identity Identity) (SubscriptionMetadata, error) {
	result := SubscriptionMetadata{Username: identity.Username, UsedBytes: "0", LimitBytes: "0", Formats: map[string]bool{}}
	owner, err := s.repo.UserByID(ctx, identity.UserID)
	if err != nil {
		return result, err
	}
	result.Username = owner.DisplayName()
	result.SubscriptionReadiness, err = s.SubscriptionReadiness(ctx, identity)
	if err != nil {
		return result, err
	}
	if !result.Ready {
		result.Incomplete = true
		return result, nil
	}
	result.URL, err = s.SubscriptionURL(identity)
	if err != nil {
		return result, err
	}
	download, err := url.Parse(result.URL)
	if err != nil {
		return result, ErrInvalid
	}
	download.Path = "/api/v1/subscriptions/" + strings.TrimPrefix(download.Path, "/subscription/")
	download.RawPath = ""
	result.DownloadURL = download.String()
	err = s.subscriptionUsage(ctx, identity, &result)
	return result, err
}

func (s *Service) readSubscriptionInventory(ctx context.Context, identity Identity) (SubscriptionMetadata, []subscription.Proxy, error) {
	var result SubscriptionMetadata
	var err error
	if identity.UserID == "" {
		result, err = s.serviceSubscriptionHeader(ctx, identity)
	} else {
		result, err = s.memberSubscriptionHeader(ctx, identity)
	}
	if err != nil || !result.Ready {
		return result, nil, err
	}
	proxies, incomplete, err := s.identityInventory(ctx, identity)
	result.Active, result.Incomplete = len(proxies) > 0, incomplete
	return result, proxies, err
}

func (s *Service) readSubscriptionMetadata(ctx context.Context, identity Identity) (SubscriptionMetadata, error) {
	result, proxies, err := s.readSubscriptionInventory(ctx, identity)
	if err != nil || !result.Ready {
		return result, err
	}
	owner := identity.UserID
	if owner == "" {
		owner = identityScope(identity)
	} else {
		proxies, err = s.ExportProxiesForUser(ctx, owner, proxies)
		if err != nil {
			return result, err
		}
		if len(proxies) > 0 && proxies[0].Tuning != nil {
			result.ConnectionOptions = subscription.TuningCompatibility(*proxies[0].Tuning, proxies)
		}
	}
	err = s.projectSubscriptionFormats(ctx, owner, proxies, &result)
	return result, err
}
func (s *Service) BearerSubscription(ctx context.Context, token, format string) ([]byte, SubscriptionMetadata, error) {
	return s.BearerSubscriptionForAgent(ctx, token, format, "")
}
func (s *Service) readBearerSubscriptionForAgent(ctx context.Context, identity Identity, explicit, agent, templateID string) ([]byte, SubscriptionMetadata, error) {
	metadata, proxies, err := s.readSubscriptionInventory(ctx, identity)
	if err != nil {
		return nil, metadata, err
	}
	if !metadata.Active {
		if metadata.Incomplete {
			return nil, metadata, &PolicyError{"XNODE_ACCESS_PENDING", ErrUnavailable}
		}
		return nil, metadata, ErrNotFound
	}
	config, err := s.SubscriptionTemplates(ctx)
	if err != nil {
		return nil, metadata, err
	}
	selection, err := selectMemberSubscription(config, explicit, agent, templateID)
	if err != nil {
		return nil, metadata, err
	}
	metadata.SelectedFormat, metadata.SelectedTemplateID, metadata.SelectionSource = selection.Format, selection.TemplateID, selection.Source
	metadata.ResponseKind, metadata.StatusCode = selection.ResponseKind, selection.StatusCode
	if selection.ResponseKind == "browser" || selection.ResponseKind == "empty-http" {
		return []byte{}, metadata, nil
	}
	proxies, err = s.ExportProxiesForUser(ctx, identity.UserID, proxies)
	if err != nil {
		return nil, metadata, err
	}
	owner := identity.UserID
	if owner == "" {
		owner = identityScope(identity)
	}
	raw, err := renderSubscriptionSelection(config, owner, selection, proxies)
	return raw, metadata, err
}
