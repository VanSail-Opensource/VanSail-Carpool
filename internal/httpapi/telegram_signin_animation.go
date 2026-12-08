package httpapi

import (
	"context"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/botcommands"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/integrations/telegram"
)

const (
	signInAnimationTimeout    = 4 * time.Second
	signInAnimationMaxTimeout = 6 * time.Second
)

var signInAnimationStep = 300 * time.Millisecond

type telegramDraftProvider interface {
	SendMessageDraft(ctx context.Context, chatID, messageThreadID, draftID int64, text string) error
}

type telegramReplyEditProvider interface {
	ReplyMarkdownV2Message(ctx context.Context, chatID, replyID int64, text string) (int64, error)
	EditMarkdownV2Message(ctx context.Context, chatID, messageID int64, text string) error
}

func (s *Server) sendAnimatedSignInReply(ctx context.Context, message *telegram.Message, frames []string, finalReply string) {
	finalReply = botcommands.Limit(finalReply)
	if len(frames) == 0 || message == nil {
		s.sendTelegramReply(ctx, message, finalReply)
		return
	}
	timeout := signInAnimationTimeout
	if extra := time.Duration(len(frames)+2) * time.Second; extra > timeout {
		timeout = min(extra, signInAnimationMaxTimeout)
	}
	animCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if draftSender, ok := s.deps.Telegram.(telegramDraftProvider); ok {
		draftID := int64(uint32(message.MessageID)) | 1
		if s.streamSignInDrafts(animCtx, draftSender, message, draftID, frames) {
			s.sendTelegramReply(ctx, message, finalReply)
			return
		}
	}
	if editor, ok := s.deps.Telegram.(telegramReplyEditProvider); ok {
		if s.streamSignInEdits(animCtx, ctx, editor, message, frames, finalReply) {
			return
		}
	}
	s.sendTelegramReply(ctx, message, finalReply)
}

func (s *Server) streamSignInDrafts(ctx context.Context, sender telegramDraftProvider, message *telegram.Message, draftID int64, frames []string) bool {
	for index, frame := range frames {
		if err := sender.SendMessageDraft(ctx, message.Chat.ID, message.MessageThreadID, draftID, botcommands.Limit(frame)); err != nil {
			if index == 0 {
				return false
			}
			return true
		}
		if !waitSignInStep(ctx) {
			return true
		}
	}
	return true
}

func (s *Server) streamSignInEdits(animCtx, finalCtx context.Context, editor telegramReplyEditProvider, message *telegram.Message, frames []string, finalReply string) bool {
	sentID, err := editor.ReplyMarkdownV2Message(animCtx, message.Chat.ID, message.MessageID, botcommands.Limit(frames[0]))
	if err != nil || sentID <= 0 {
		return false
	}
	for _, frame := range frames[1:] {
		if !waitSignInStep(animCtx) {
			break
		}
		if editErr := editor.EditMarkdownV2Message(animCtx, message.Chat.ID, sentID, botcommands.Limit(frame)); editErr != nil {
			break
		}
	}
	_ = waitSignInStep(animCtx)
	if err := editor.EditMarkdownV2Message(finalCtx, message.Chat.ID, sentID, finalReply); err != nil {
		s.deps.Logger.Warn("finalize animated Telegram signin reply", "chat_id", message.Chat.ID, "message_id", sentID, "error", err)
	}
	return true
}

func waitSignInStep(ctx context.Context) bool {
	if signInAnimationStep <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(signInAnimationStep)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
