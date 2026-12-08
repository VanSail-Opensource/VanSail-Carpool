package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/activity"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/botcommands"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/integrations/telegram"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
)

type fakeMinimalTelegram struct {
	sent []string
}

func (f *fakeMinimalTelegram) SendMarkdownV2Message(_ context.Context, _, _ int64, text string) error {
	f.sent = append(f.sent, text)
	return nil
}

func (f *fakeMinimalTelegram) AnswerPreCheckoutQuery(_ context.Context, _ string, _ bool, _ string) error {
	return nil
}

type fakeAnimatedTelegram struct {
	fakeMinimalTelegram
	draftErr error
	drafts   []string
	replied  []string
	edits    []string
}

func (f *fakeAnimatedTelegram) SendMessageDraft(_ context.Context, _, _, draftID int64, text string) error {
	if draftID == 0 {
		return errors.New("zero draft id")
	}
	if f.draftErr != nil {
		return f.draftErr
	}
	f.drafts = append(f.drafts, text)
	return nil
}

func (f *fakeAnimatedTelegram) ReplyMarkdownV2Message(_ context.Context, _, _ int64, text string) (int64, error) {
	f.replied = append(f.replied, text)
	return 77, nil
}

func (f *fakeAnimatedTelegram) EditMarkdownV2Message(_ context.Context, _, _ int64, text string) error {
	f.edits = append(f.edits, text)
	return nil
}

func TestAnimatedSignInReplyPaths(t *testing.T) {
	prev := signInAnimationStep
	signInAnimationStep = 0
	t.Cleanup(func() { signInAnimationStep = prev })

	msg := &telegram.Message{MessageID: 12, Chat: telegram.Chat{ID: -1001}}
	copyText := botcommands.Text(botcommands.English)
	fresh := activity.DailyCheckIn{RewardMinor: 150, BalanceAfterMinor: 450}
	frames := botcommands.FormatCheckInAnimationFrames(copyText, fresh, model.TXBMoney(150))
	if len(frames) != 3 {
		t.Fatalf("expected 3 frames, got %d", len(frames))
	}
	if claimed := botcommands.FormatCheckInAnimationFrames(copyText, activity.DailyCheckIn{AlreadyClaimed: true}, model.TXBMoney(150)); len(claimed) != 0 {
		t.Fatalf("expected no animation frames for already claimed check-in, got %d", len(claimed))
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("draft primary", func(t *testing.T) {
		tg := &fakeAnimatedTelegram{}
		srv := &Server{deps: Dependencies{Telegram: tg, Logger: logger}}
		srv.sendAnimatedSignInReply(context.Background(), msg, frames, "final")
		if len(tg.drafts) != 3 || len(tg.sent) != 1 || tg.sent[0] != "final" || len(tg.replied) != 0 {
			t.Fatalf("unexpected draft calls: drafts=%d sent=%v replied=%d", len(tg.drafts), tg.sent, len(tg.replied))
		}
	})

	t.Run("edit fallback", func(t *testing.T) {
		tg := &fakeAnimatedTelegram{draftErr: errors.New("unsupported")}
		srv := &Server{deps: Dependencies{Telegram: tg, Logger: logger}}
		srv.sendAnimatedSignInReply(context.Background(), msg, frames, "final")
		if len(tg.replied) != 1 || len(tg.edits) != 3 || tg.edits[2] != "final" || len(tg.sent) != 0 {
			t.Fatalf("unexpected edit fallback calls: replied=%d edits=%v sent=%d", len(tg.replied), tg.edits, len(tg.sent))
		}
	})

	t.Run("minimal provider", func(t *testing.T) {
		tg := &fakeMinimalTelegram{}
		srv := &Server{deps: Dependencies{Telegram: tg, Logger: logger}}
		srv.sendAnimatedSignInReply(context.Background(), msg, frames, "final")
		if len(tg.sent) != 1 || tg.sent[0] != "final" {
			t.Fatalf("unexpected minimal calls: %v", tg.sent)
		}
	})

	t.Run("boosted multiplier frames", func(t *testing.T) {
		boosted := activity.DailyCheckIn{BaseRewardMinor: 100, BoostCount: 3, RewardMinor: 150, BalanceAfterMinor: 450}
		boostFrames := botcommands.FormatCheckInAnimationFramesWithBase(copyText, boosted, model.TXBMoney(100), model.TXBMoney(150))
		if len(boostFrames) != 5 {
			t.Fatalf("expected 5 frames for >1x boost, got %d: %v", len(boostFrames), boostFrames)
		}
		tg := &fakeAnimatedTelegram{draftErr: errors.New("unsupported")}
		srv := &Server{deps: Dependencies{Telegram: tg, Logger: logger}}
		srv.sendAnimatedSignInReply(context.Background(), msg, boostFrames, "final-boosted")
		if len(tg.replied) != 1 || len(tg.edits) != 5 || tg.edits[4] != "final-boosted" {
			t.Fatalf("unexpected boosted edit calls: replied=%d edits=%v", len(tg.replied), tg.edits)
		}
	})
}
