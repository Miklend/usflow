package bot

import (
	"log"
	"sort"
	"strings"
	"usflow/services/bot/internal/api_client"
	"usflow/services/bot/internal/state"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	tg    *tgbotapi.BotAPI
	api   *api_client.Client
	state state.Store
}

func New(tg *tgbotapi.BotAPI, api *api_client.Client, st state.Store) *Bot {
	return &Bot{tg: tg, api: api, state: st}
}

func (b *Bot) Run() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := b.tg.GetUpdatesChan(u)

	for upd := range updates {
		if upd.Message != nil {
			b.onMessage(upd.Message)
		} else if upd.CallbackQuery != nil {
			b.onCallback(upd.CallbackQuery)
		}
	}
}

func (b *Bot) onMessage(m *tgbotapi.Message) {
	if m.IsCommand() && m.Command() == "start" {
		// Auth user on /start to reduce friction later.
		_, _ = b.ensureAuthToken(m.From)
		msg := tgbotapi.NewMessage(m.Chat.ID, "Привет! Напиши любое сообщение, и я помогу добавить это как активность.")
		_, _ = b.tg.Send(msg)
		return
	}
	if m.Text == "" {
		return
	}
	title := strings.TrimSpace(m.Text)
	if title == "" {
		return
	}
	log.Printf("incoming text: %q", title)

	token, err := b.ensureAuthToken(m.From)
	if err != nil {
		_, _ = b.tg.Send(tgbotapi.NewMessage(m.Chat.ID, "Не удалось авторизоваться. Проверь, что usflow-api запущен."))
		return
	}

	groups, err := b.api.ListActivityGroups(token)
	if err != nil {
		_, _ = b.tg.Send(tgbotapi.NewMessage(m.Chat.ID, "Не удалось получить группы активностей."))
		return
	}
	if len(groups) == 0 {
		if _, err := b.api.CreateActivityGroup(token, "Без категории"); err != nil {
			// ignore and try list again
		}
		groups, _ = b.api.ListActivityGroups(token)
	}
	if len(groups) == 0 {
		_, _ = b.tg.Send(tgbotapi.NewMessage(m.Chat.ID, "Нет групп активностей. Создай группу в Mini App и попробуй снова."))
		return
	}

	draft := state.Draft{
		TelegramUserID: int64(m.From.ID),
		Title:          title,
		AuthToken:      token,
		RoomIDs:        map[string]bool{},
	}
	b.state.Set(draft.TelegramUserID, draft)

	msg := tgbotapi.NewMessage(m.Chat.ID, "Выбери категорию:")
	msg.ReplyMarkup = b.keyboardCategories(groups)
	_, _ = b.tg.Send(msg)
}

func (b *Bot) onCallback(q *tgbotapi.CallbackQuery) {
	if q.Data == "" || q.From == nil {
		return
	}
	if q.Message == nil {
		_ = b.answerCallback(q, "Unsupported callback context.")
		return
	}
	uid := int64(q.From.ID)
	draft, ok := b.state.Get(uid)
	if !ok {
		_ = b.answerCallback(q, "Сессия устарела. Напиши сообщение заново.")
		return
	}

	switch {
	case strings.HasPrefix(q.Data, "cat:"):
		groupID := strings.TrimPrefix(q.Data, "cat:")
		draft.ActivityGroupID = groupID
		b.state.Set(uid, draft)

		rooms, err := b.api.ListRooms(draft.AuthToken)
		if err != nil {
			_ = b.answerCallback(q, "Не удалось получить комнаты.")
			return
		}
		if len(rooms) == 0 {
			b.state.Delete(uid)
			_ = b.answerCallback(q, "Нет комнат. Сначала создай комнату в Mini App.")
			_, _ = b.tg.Send(tgbotapi.NewMessage(q.Message.Chat.ID, "Сначала создай комнату в Mini App, затем попробуй снова."))
			return
		}

		edit := tgbotapi.NewEditMessageText(q.Message.Chat.ID, q.Message.MessageID, "Выбери комнаты (можно несколько), затем нажми «Готово».")
		edit.ReplyMarkup = b.keyboardRooms(rooms, draft.RoomIDs)
		_, _ = b.tg.Send(edit)
		_ = b.answerCallback(q, "Ок")
		return

	case strings.HasPrefix(q.Data, "room:"):
		roomID := strings.TrimPrefix(q.Data, "room:")
		if draft.RoomIDs == nil {
			draft.RoomIDs = map[string]bool{}
		}
		draft.RoomIDs[roomID] = !draft.RoomIDs[roomID]
		b.state.Set(uid, draft)

		rooms, err := b.api.ListRooms(draft.AuthToken)
		if err != nil {
			_ = b.answerCallback(q, "Не удалось получить комнаты.")
			return
		}
		edit := tgbotapi.NewEditMessageReplyMarkup(q.Message.Chat.ID, q.Message.MessageID, *b.keyboardRooms(rooms, draft.RoomIDs))
		_, _ = b.tg.Send(edit)
		_ = b.answerCallback(q, "Ок")
		return

	case q.Data == "done":
		var roomIDs []string
		for id, v := range draft.RoomIDs {
			if v {
				roomIDs = append(roomIDs, id)
			}
		}
		sort.Strings(roomIDs)
		if len(roomIDs) == 0 {
			_ = b.answerCallback(q, "Выбери хотя бы одну комнату.")
			return
		}
		if draft.ActivityGroupID == "" {
			_ = b.answerCallback(q, "Сначала выбери категорию.")
			return
		}
		a, err := b.api.CreateActivity(draft.AuthToken, draft.ActivityGroupID, draft.Title, roomIDs)
		if err != nil {
			_ = b.answerCallback(q, "Ошибка при создании активности.")
			_, _ = b.tg.Send(tgbotapi.NewMessage(q.Message.Chat.ID, "Не удалось создать активность через API."))
			return
		}
		b.state.Delete(uid)
		_ = b.answerCallback(q, "Готово")
		_, _ = b.tg.Send(tgbotapi.NewMessage(q.Message.Chat.ID, "Готово. Активность добавлена: "+a.Title))
		return
	}

	_ = b.answerCallback(q, "Неизвестная команда.")
}

func (b *Bot) ensureAuthToken(u *tgbotapi.User) (string, error) {
	name := strings.TrimSpace(strings.TrimSpace(u.FirstName + " " + u.LastName))
	if name == "" && u.UserName != "" {
		name = u.UserName
	}
	return b.api.AuthTelegram(int64(u.ID), name)
}

func (b *Bot) answerCallback(q *tgbotapi.CallbackQuery, text string) error {
	cfg := tgbotapi.NewCallback(q.ID, text)
	_, err := b.tg.Request(cfg)
	return err
}

func (b *Bot) keyboardCategories(groups []api_client.ActivityGroup) *tgbotapi.InlineKeyboardMarkup {
	var row []tgbotapi.InlineKeyboardButton
	var rows [][]tgbotapi.InlineKeyboardButton
	for _, g := range groups {
		row = append(row, tgbotapi.NewInlineKeyboardButtonData(g.Title, "cat:"+g.ID))
		if len(row) == 2 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	m := tgbotapi.NewInlineKeyboardMarkup(rows...)
	return &m
}

func (b *Bot) keyboardRooms(rooms []api_client.Room, selected map[string]bool) *tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton
	for _, r := range rooms {
		prefix := "▫️ "
		if selected != nil && selected[r.ID] {
			prefix = "✅ "
		}
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(prefix+r.Title, "room:"+r.ID),
		))
	}
	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("Готово", "done"),
	))
	m := tgbotapi.NewInlineKeyboardMarkup(rows...)
	return &m
}
