package telegram

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Alert struct {
	ServerName string
	User       string
	SourceIP   string
	Time       time.Time
	Hostname   string
	Status     string
}

func FormatAlert(a Alert) string {
	ts := a.Time.UTC().Format("2006-01-02 15:04:05 UTC")
	return fmt.Sprintf(
		"🔐 SSH Login Alert\n\nServer: %s\nUser: %s\nSource IP: %s\nTime: %s\nHostname: %s\n\nStatus: %s",
		a.ServerName,
		a.User,
		a.SourceIP,
		ts,
		a.Hostname,
		a.Status,
	)
}

func SendMessage(token, chatID, text string) error {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return err
	}
	id, err := strconv.ParseInt(chatID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid chat id: %w", err)
	}
	msg := tgbotapi.NewMessage(id, text)
	msg.DisableWebPagePreview = true
	_, err = bot.Send(msg)
	return err
}

// ValidateCredentials проверяет корректность Telegram токена и chat ID
func ValidateCredentials(token, chatID string) error {
	if token == "" {
		return fmt.Errorf("telegram token is empty")
	}
	if chatID == "" {
		return fmt.Errorf("telegram chat ID is empty")
	}

	// Проверка формата токена (должен быть в формате "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11")
	if !strings.Contains(token, ":") || len(token) < 20 {
		return fmt.Errorf("invalid telegram token format")
	}

	// Проверка что chat ID это число
	_, err := strconv.ParseInt(chatID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid chat ID format: must be a number")
	}

	// Попытка создать бот для проверки токена
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return fmt.Errorf("invalid telegram token: %w", err)
	}

	// Получаем информацию о боте для проверки
	_, err = bot.GetMe()
	if err != nil {
		return fmt.Errorf("failed to verify bot token: %w", err)
	}

	return nil
}
