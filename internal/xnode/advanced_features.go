package xnode

import (
	"context"
	"errors"
	"fmt"
	"time"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

const (
	WarningAckVersion = 1
)

var (
	ErrAIAssistedForbidden = errors.New("AI_ASSISTED_FORBIDDEN")
	ErrAdvancedRequired    = errors.New("ADVANCED_FEATURE_REQUIRED")
	ErrWarningTokenInvalid = errors.New("ADVANCED_WARNING_TOKEN_INVALID")
	ErrWarningTooFast      = errors.New("ADVANCED_WARNING_TOO_FAST")
)

type AdvancedFeatureState struct {
	UserID             string     `json:"userId,omitempty"`
	Enabled            bool       `json:"enabled"`
	EnabledAt          *time.Time `json:"enabledAt,omitempty"`
	DisabledAt         *time.Time `json:"disabledAt,omitempty"`
	CooldownUntil      *time.Time `json:"cooldownUntil,omitempty"`
	WarningAckVersion  int        `json:"warningAckVersion"`
	FingerprintProfile string     `json:"fingerprintProfile"`
	EIMNATEnabled      bool       `json:"eimNatEnabled"`
	Revision           int64      `json:"revision"`
	UpdatedAt          time.Time  `json:"updatedAt"`
	AccountEligible    bool       `json:"accountEligible"`
	EligibleAt         *time.Time `json:"eligibleAt,omitempty"`
	AccountAgeDays     int        `json:"accountAgeDays"`
	RequiredAgeDays    int        `json:"requiredAgeDays"`
	GlobalEnabled      bool       `json:"globalEnabled"`
	HasExistingDIY     bool       `json:"hasExistingDiy"`
	ReadOnlyDIY        bool       `json:"readOnlyDiy"`
	FingerprintCapable int        `json:"fingerprintCapableNodes"`
	EIMNATCapable      int        `json:"eimNatCapableNodes"`
	TotalNodes         int        `json:"totalNodes"`
}

type AbuseTierLogWrite struct {
	UserID        string
	NodeID        string
	NodeName      string
	Direction     string
	FromTier      uint8
	ToTier        uint8
	ScoreBps      int
	ActionSummary string
	OccurredAt    time.Time
}

type AbuseTierLogEntry struct {
	ID            int64     `json:"id"`
	NodeName      string    `json:"nodeName"`
	Direction     string    `json:"direction"`
	FromTier      uint8     `json:"fromTier"`
	ToTier        uint8     `json:"toTier"`
	Score         float64   `json:"score"`
	ActionSummary string    `json:"actionSummary"`
	OccurredAt    time.Time `json:"occurredAt"`
}

type MemberAbuseLogsView struct {
	MaxScore  *float64            `json:"maxScore"`
	MaxTier   uint8               `json:"maxTier"`
	NodeName  string              `json:"nodeName,omitempty"`
	Available bool                `json:"available"`
	Logs      []AbuseTierLogEntry `json:"logs"`
	FetchedAt time.Time           `json:"fetchedAt"`
}

type AdvancedRepository interface {
	UserAdvancedFeatures(context.Context, string) (AdvancedFeatureState, error)
	EnableAdvancedFeatures(context.Context, string, int, time.Time) (AdvancedFeatureState, error)
	DisableAndResetAdvancedFeatures(context.Context, string, bool, time.Time) (AdvancedFeatureState, error)
	ClearAdvancedCooldown(context.Context, string, time.Time) (AdvancedFeatureState, error)
	UpdateAdvancedNetworkSettings(context.Context, string, string, bool, time.Time) (AdvancedFeatureState, error)
	AllAdvancedFeatureSettings(context.Context) (map[string]AdvancedFeatureState, error)
	UserCreatedAt(context.Context, string) (time.Time, error)
	HasExistingDIY(context.Context, string) (bool, error)
	RecordAbuseTierTransition(context.Context, AbuseTierLogWrite) error
	UserAbuseTierLogs(context.Context, string) ([]AbuseTierLogEntry, error)
	RecordXNodeAbuseEvent(context.Context, string, string, string, string, any, time.Time) error
	RecordTrafficBatchDedupe(context.Context, string, string, time.Time) (bool, error)
}

func (s *Service) advancedRepo() (AdvancedRepository, bool) {
	base := s.repo
	for {
		switch r := base.(type) {
		case *compileReads:
			base = r.Repository
		default:
			v, ok := base.(AdvancedRepository)
			return v, ok
		}
	}
}

func (s *Service) requireAdvancedEnabled(ctx context.Context, userID string) error {
	if err := requireHumanMember(ctx); err != nil {
		return err
	}
	repo, ok := s.advancedRepo()
	if !ok {
		return ErrUnavailable
	}
	st, err := repo.UserAdvancedFeatures(ctx, userID)
	if err != nil {
		return err
	}
	if !st.Enabled {
		return ErrAdvancedRequired
	}
	return nil
}

func (s *Service) warningTokens() *warningTokenManager {
	s.warningOnce.Do(func() {
		s.warnings = newWarningTokenManager()
	})
	return s.warnings
}

func (s *Service) AdvancedStatus(ctx context.Context, userID string) (AdvancedFeatureState, error) {
	if err := requireHumanMember(ctx); err != nil {
		return AdvancedFeatureState{}, err
	}
	repo, ok := s.advancedRepo()
	if !ok {
		return AdvancedFeatureState{}, ErrUnavailable
	}
	st, err := repo.UserAdvancedFeatures(ctx, userID)
	if err != nil {
		return st, err
	}
	global, _ := s.Global(ctx)
	reqDays := global.AdvancedMinAccountDays
	if reqDays <= 0 {
		reqDays = 30
	}
	st.GlobalEnabled = global.AdvancedFeaturesEnabled
	st.RequiredAgeDays = reqDays
	now := s.now().UTC()
	if created, err := repo.UserCreatedAt(ctx, userID); err == nil {
		eligibleAt := created.Add(time.Duration(reqDays) * 24 * time.Hour)
		st.EligibleAt = &eligibleAt
		st.AccountAgeDays = max(0, int(now.Sub(created).Hours()/24))
		st.AccountEligible = !now.Before(eligibleAt)
	}
	hasDIY, _ := repo.HasExistingDIY(ctx, userID)
	st.HasExistingDIY = hasDIY
	st.ReadOnlyDIY = hasDIY && !st.Enabled
	if s.master != nil {
		total, fp, eim := s.master.nodeAdvancedCounts()
		st.TotalNodes = total
		st.FingerprintCapable = fp
		st.EIMNATCapable = eim
	}
	return st, nil
}

func (s *Service) IssueAdvancedWarningSession(ctx context.Context, userID string) (string, time.Time, error) {
	if err := requireHumanMember(ctx); err != nil {
		return "", time.Time{}, err
	}
	st, err := s.AdvancedStatus(ctx, userID)
	if err != nil {
		return "", time.Time{}, err
	}
	if !st.GlobalEnabled {
		return "", time.Time{}, ErrUnavailable
	}
	if !st.AccountEligible && st.EligibleAt != nil {
		return "", time.Time{}, &AdvancedAccountTooNewError{EligibleAt: *st.EligibleAt}
	}
	if st.CooldownUntil != nil && s.now().Before(*st.CooldownUntil) {
		return "", time.Time{}, &AdvancedCooldownError{Until: *st.CooldownUntil}
	}
	tok, exp := s.warningTokens().Issue(userID, s.now())
	return tok, exp, nil
}

func (s *Service) EnableAdvanced(ctx context.Context, userID, warningToken string) (AdvancedFeatureState, error) {
	if err := requireHumanMember(ctx); err != nil {
		return AdvancedFeatureState{}, err
	}
	repo, ok := s.advancedRepo()
	if !ok {
		return AdvancedFeatureState{}, ErrUnavailable
	}
	st, err := s.AdvancedStatus(ctx, userID)
	if err != nil {
		return AdvancedFeatureState{}, err
	}
	if !st.GlobalEnabled {
		return AdvancedFeatureState{}, ErrUnavailable
	}
	if !st.AccountEligible && st.EligibleAt != nil {
		return AdvancedFeatureState{}, &AdvancedAccountTooNewError{EligibleAt: *st.EligibleAt}
	}
	now := s.now()
	if st.CooldownUntil != nil && now.Before(*st.CooldownUntil) {
		return AdvancedFeatureState{}, &AdvancedCooldownError{Until: *st.CooldownUntil}
	}
	if err := s.warningTokens().Consume(userID, warningToken, now); err != nil {
		return AdvancedFeatureState{}, err
	}
	if _, err := repo.EnableAdvancedFeatures(ctx, userID, WarningAckVersion, now); err != nil {
		return AdvancedFeatureState{}, err
	}
	return s.AdvancedStatus(ctx, userID)
}

func (s *Service) DisableAdvanced(ctx context.Context, userID string, applyCooldown bool) (AdvancedFeatureState, error) {
	if err := requireHumanMember(ctx); err != nil {
		return AdvancedFeatureState{}, err
	}
	repo, ok := s.advancedRepo()
	if !ok {
		return AdvancedFeatureState{}, ErrUnavailable
	}
	if _, err := repo.DisableAndResetAdvancedFeatures(ctx, userID, applyCooldown, s.now()); err != nil {
		return AdvancedFeatureState{}, err
	}
	s.localCompileRevision.Add(1)
	if s.master != nil {
		s.master.wakeState()
	}
	return s.AdvancedStatus(ctx, userID)
}

func (s *Service) ClearAdvancedCooldown(ctx context.Context, userID string) (AdvancedFeatureState, error) {
	repo, ok := s.advancedRepo()
	if !ok {
		return AdvancedFeatureState{}, ErrUnavailable
	}
	if _, err := repo.ClearAdvancedCooldown(ctx, userID, s.now()); err != nil {
		return AdvancedFeatureState{}, err
	}
	return s.AdvancedStatus(ctx, userID)
}

func (s *Service) UpdateAdvancedNetwork(ctx context.Context, userID, fingerprint string, eimNAT bool) (AdvancedFeatureState, error) {
	if err := requireHumanMember(ctx); err != nil {
		return AdvancedFeatureState{}, err
	}
	if !wire.ValidFingerprintProfile(fingerprint) {
		return AdvancedFeatureState{}, fmt.Errorf("%w: invalid fingerprint profile", ErrInvalid)
	}
	fingerprint = wire.NormalizeFingerprintProfile(fingerprint)
	repo, ok := s.advancedRepo()
	if !ok {
		return AdvancedFeatureState{}, ErrUnavailable
	}
	if _, err := repo.UpdateAdvancedNetworkSettings(ctx, userID, fingerprint, eimNAT, s.now()); err != nil {
		return AdvancedFeatureState{}, err
	}
	s.localCompileRevision.Add(1)
	if s.master != nil {
		s.master.wakeState()
	}
	return s.AdvancedStatus(ctx, userID)
}
