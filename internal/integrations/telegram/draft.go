package telegram

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/telegramformat"
)

// SendMessageDraft streams a non-permanent Bot API draft update for animated replies.
func (c *Client) SendMessageDraft(ctx context.Context, chatID, messageThreadID, draftID int64, text string) error {
	trimmed := strings.TrimSpace(telegramformat.Limit(text))
	if chatID == 0 || draftID == 0 || trimmed == "" || utf8.RuneCountInString(trimmed) > telegramMessageLimit {
		return errors.New("telegram draft requires a chat id, non-zero draft id, and 1-4096 characters")
	}
	payload := struct {
		ChatID          int64  `json:"chat_id"`
		MessageThreadID int64  `json:"message_thread_id,omitempty"`
		DraftID         int64  `json:"draft_id"`
		Text            string `json:"text"`
		ParseMode       string `json:"parse_mode,omitempty"`
	}{
		ChatID:          chatID,
		MessageThreadID: messageThreadID,
		DraftID:         draftID,
		Text:            trimmed,
		ParseMode:       "MarkdownV2",
	}
	if err := c.booleanCall(ctx, "sendMessageDraft", payload); err != nil {
		if !isEntityParseError(err) {
			return err
		}
		payload.Text = telegramformat.PlainText(trimmed)
		payload.ParseMode = ""
		return c.booleanCall(ctx, "sendMessageDraft", payload)
	}
	return nil
}
