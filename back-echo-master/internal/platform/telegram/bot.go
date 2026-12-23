// Package telegram is a minimal Telegram Bot API client (long polling + sendMessage).
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	token   string
	baseURL string
	http    *http.Client
}

func NewClient(token, baseURL string) *Client {
	if baseURL == "" {
		baseURL = "https://api.telegram.org"
	}
	return &Client{
		token:   token,
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 70 * time.Second},
	}
}

type User struct {
	ID           int64  `json:"id"`
	FirstName    string `json:"first_name"`
	Username     string `json:"username"`
	LanguageCode string `json:"language_code"`
}

type Chat struct {
	ID int64 `json:"id"`
	// Type: "private" (odam bilan shaxsiy chat), "group", "supergroup", "channel".
	Type string `json:"type"`
}

type Message struct {
	MessageID int64  `json:"message_id"`
	From      *User  `json:"from"`
	Chat      Chat   `json:"chat"`
	Text      string `json:"text"`
	Caption   string `json:"caption"`
	// Photo holds the same picture in several sizes; the last one is the largest.
	Photo    []PhotoSize  `json:"photo"`
	Document *DocumentRef `json:"document"`
	// ReplyToMessage is set when the sender replied to a message (admin answering a relayed question).
	ReplyToMessage *Message `json:"reply_to_message"`
}

type PhotoSize struct {
	FileID   string `json:"file_id"`
	FileSize int64  `json:"file_size"`
}

type DocumentRef struct {
	FileID   string `json:"file_id"`
	MimeType string `json:"mime_type"`
	FileSize int64  `json:"file_size"`
}

// ImageFileID returns the file_id of a photo (largest size) or an image document; "" if none.
func (m *Message) ImageFileID() string {
	if m == nil {
		return ""
	}
	if n := len(m.Photo); n > 0 {
		return m.Photo[n-1].FileID
	}
	if m.Document != nil && strings.HasPrefix(m.Document.MimeType, "image/") {
		return m.Document.FileID
	}
	return ""
}

type Update struct {
	UpdateID      int64          `json:"update_id"`
	Message       *Message       `json:"message"`
	CallbackQuery *CallbackQuery `json:"callback_query"`
}

type WebAppInfo struct {
	URL string `json:"url"`
}

type InlineKeyboardButton struct {
	Text   string      `json:"text"`
	WebApp *WebAppInfo `json:"web_app,omitempty"`
	// URL button: the only kind allowed in channel posts (web_app is not).
	URL string `json:"url,omitempty"`
	// CallbackData comes back in Update.CallbackQuery when pressed.
	CallbackData string `json:"callback_data,omitempty"`
}

type CallbackQuery struct {
	ID      string   `json:"id"`
	From    *User    `json:"from"`
	Message *Message `json:"message"`
	Data    string   `json:"data"`
}

type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}

type SendMessage struct {
	ChatID      int64                 `json:"chat_id"`
	Text        string                `json:"text"`
	ParseMode   string                `json:"parse_mode,omitempty"`
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

type MenuButtonWebApp struct {
	Type   string     `json:"type"`
	Text   string     `json:"text"`
	WebApp WebAppInfo `json:"web_app"`
}

func (c *Client) GetUpdates(ctx context.Context, offset int64, timeoutSec int) ([]Update, error) {
	var out []Update
	err := c.call(ctx, "getUpdates", map[string]any{
		"offset":          offset,
		"timeout":         timeoutSec,
		"allowed_updates": []string{"message", "callback_query"},
	}, &out)
	return out, err
}

func (c *Client) SendMessage(ctx context.Context, msg SendMessage) error {
	return c.call(ctx, "sendMessage", msg, nil)
}

// SendWebAppMessage sends text with one button that opens the Mini App at buttonURL.
// Web App buttons work in the user's private chat with the bot, which is where notifications go.
func (c *Client) SendWebAppMessage(ctx context.Context, chatID int64, text, buttonText, buttonURL string) error {
	msg := SendMessage{ChatID: chatID, Text: text}
	if buttonText != "" && buttonURL != "" {
		msg.ReplyMarkup = &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{{
			{Text: buttonText, WebApp: &WebAppInfo{URL: buttonURL}},
		}}}
	}
	return c.SendMessage(ctx, msg)
}

// SendKeyboard sends text with an arbitrary inline keyboard to a user.
func (c *Client) SendKeyboard(ctx context.Context, chatID int64, text string, markup *InlineKeyboardMarkup) error {
	return c.call(ctx, "sendMessage", SendMessage{ChatID: chatID, Text: text, ReplyMarkup: markup}, nil)
}

// EditMessage rewrites a bot message in a private chat (text + keyboard; nil keyboard removes it).
func (c *Client) EditMessage(ctx context.Context, chatID, messageID int64, text string, markup *InlineKeyboardMarkup) error {
	payload := map[string]any{"chat_id": chatID, "message_id": messageID, "text": text, "disable_web_page_preview": true}
	if markup != nil {
		payload["reply_markup"] = markup
	}
	return c.call(ctx, "editMessageText", payload, nil)
}

// AnswerCallback stops the button spinner, optionally with a small toast.
func (c *Client) AnswerCallback(ctx context.Context, callbackID, text string) error {
	payload := map[string]any{"callback_query_id": callbackID}
	if text != "" {
		payload["text"] = text
	}
	return c.call(ctx, "answerCallbackQuery", payload, nil)
}

// SendToChat posts text to any chat ("@channel" or numeric id) with an optional URL button
// and returns the message id, so the post can be edited later.
func (c *Client) SendToChat(ctx context.Context, chat any, text, buttonText, buttonURL string) (int64, error) {
	payload := map[string]any{"chat_id": chat, "text": text, "disable_web_page_preview": true}
	if buttonText != "" && buttonURL != "" {
		payload["reply_markup"] = InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{{{Text: buttonText, URL: buttonURL}}}}
	}
	var msg struct {
		MessageID int64 `json:"message_id"`
	}
	if err := c.call(ctx, "sendMessage", payload, &msg); err != nil {
		return 0, err
	}
	return msg.MessageID, nil
}

// EditChatMessage replaces the text of an earlier post; an empty button removes the keyboard.
func (c *Client) EditChatMessage(ctx context.Context, chat any, messageID int64, text, buttonText, buttonURL string) error {
	payload := map[string]any{"chat_id": chat, "message_id": messageID, "text": text, "disable_web_page_preview": true}
	if buttonText != "" && buttonURL != "" {
		payload["reply_markup"] = InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{{{Text: buttonText, URL: buttonURL}}}}
	}
	return c.call(ctx, "editMessageText", payload, nil)
}

// GetMe returns the bot's own username (for t.me deep links).
func (c *Client) GetMe(ctx context.Context) (User, error) {
	var me User
	err := c.call(ctx, "getMe", map[string]any{}, &me)
	return me, err
}

// SendMedia sends a photo, video or document ("photo" | "video" | "document") with a caption and an
// optional Mini App button. With data it uploads the file; otherwise it re-sends fileID.
// Returns the Telegram file_id so the same file can be sent to others without re-uploading.
func (c *Client) SendMedia(ctx context.Context, chatID int64, kind, fileID, filename string, data []byte, caption, buttonText, buttonURL string) (string, error) {
	method := map[string]string{"photo": "sendPhoto", "video": "sendVideo", "document": "sendDocument"}[kind]
	if method == "" {
		return "", fmt.Errorf("telegram: unknown media kind %q", kind)
	}
	var markup *InlineKeyboardMarkup
	if buttonText != "" && buttonURL != "" {
		markup = &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{{
			{Text: buttonText, WebApp: &WebAppInfo{URL: buttonURL}},
		}}}
	}

	var msg struct {
		Photo []struct {
			FileID string `json:"file_id"`
		} `json:"photo"`
		Video *struct {
			FileID string `json:"file_id"`
		} `json:"video"`
		Document *struct {
			FileID string `json:"file_id"`
		} `json:"document"`
	}
	if len(data) == 0 {
		payload := map[string]any{"chat_id": chatID, kind: fileID, "caption": caption}
		if markup != nil {
			payload["reply_markup"] = markup
		}
		if err := c.call(ctx, method, payload, &msg); err != nil {
			return "", err
		}
	} else {
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		_ = w.WriteField("chat_id", strconv.FormatInt(chatID, 10))
		if caption != "" {
			_ = w.WriteField("caption", caption)
		}
		if markup != nil {
			raw, _ := json.Marshal(markup)
			_ = w.WriteField("reply_markup", string(raw))
		}
		if filename == "" {
			filename = "file"
		}
		part, err := w.CreateFormFile(kind, filename)
		if err != nil {
			return "", err
		}
		if _, err := part.Write(data); err != nil {
			return "", err
		}
		if err := w.Close(); err != nil {
			return "", err
		}
		if err := c.post(ctx, method, w.FormDataContentType(), &body, &msg); err != nil {
			return "", err
		}
	}

	switch {
	case len(msg.Photo) > 0:
		return msg.Photo[len(msg.Photo)-1].FileID, nil // largest size
	case msg.Video != nil:
		return msg.Video.FileID, nil
	case msg.Document != nil:
		return msg.Document.FileID, nil
	}
	return "", nil
}

// DownloadFile fetches a file the user sent to the bot (getFile + file download).
// Telegram serves bot files up to 20 MB this way.
func (c *Client) DownloadFile(ctx context.Context, fileID string) ([]byte, string, error) {
	var info struct {
		FilePath string `json:"file_path"`
	}
	if err := c.call(ctx, "getFile", map[string]any{"file_id": fileID}, &info); err != nil {
		return nil, "", err
	}
	if info.FilePath == "" {
		return nil, "", fmt.Errorf("telegram getFile: empty file_path")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/file/bot%s/%s", c.baseURL, c.token, info.FilePath), nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("telegram file: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("telegram file: status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 25<<20))
	if err != nil {
		return nil, "", err
	}
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" || contentType == "application/octet-stream" {
		contentType = http.DetectContentType(data)
	}
	return data, contentType, nil
}

// SetMenuButton makes the button next to the chat input open the Mini App.
func (c *Client) SetMenuButton(ctx context.Context, text, url string) error {
	return c.call(ctx, "setChatMenuButton", map[string]any{
		"menu_button": MenuButtonWebApp{Type: "web_app", Text: text, WebApp: WebAppInfo{URL: url}},
	}, nil)
}

func (c *Client) call(ctx context.Context, method string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return c.post(ctx, method, "application/json", bytes.NewReader(body), out)
}

func (c *Client) post(ctx context.Context, method, contentType string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/bot%s/%s", c.baseURL, c.token, method), body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("telegram %s: %w", method, err)
	}
	defer resp.Body.Close()

	var envelope struct {
		OK          bool            `json:"ok"`
		Description string          `json:"description"`
		Result      json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("telegram %s: decode: %w", method, err)
	}
	if !envelope.OK {
		return fmt.Errorf("telegram %s: %s", method, envelope.Description)
	}
	if out != nil {
		return json.Unmarshal(envelope.Result, out)
	}
	return nil
}

// SendVideo uploads a video (data) or re-sends it by fileID, playable while downloading
// (supports_streaming). Returns the Telegram file_id for re-sending.
func (c *Client) SendVideo(ctx context.Context, chatID int64, fileID, filename string, data []byte, caption string) (string, error) {
	var msg struct {
		Video *struct {
			FileID string `json:"file_id"`
		} `json:"video"`
	}
	if len(data) == 0 {
		payload := map[string]any{"chat_id": chatID, "video": fileID, "caption": caption, "supports_streaming": true}
		if err := c.call(ctx, "sendVideo", payload, &msg); err != nil {
			return "", err
		}
	} else {
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		_ = w.WriteField("chat_id", strconv.FormatInt(chatID, 10))
		_ = w.WriteField("supports_streaming", "true")
		if caption != "" {
			_ = w.WriteField("caption", caption)
		}
		part, err := w.CreateFormFile("video", filename)
		if err != nil {
			return "", err
		}
		if _, err := part.Write(data); err != nil {
			return "", err
		}
		if err := w.Close(); err != nil {
			return "", err
		}
		if err := c.post(ctx, "sendVideo", w.FormDataContentType(), &body, &msg); err != nil {
			return "", err
		}
	}
	if msg.Video == nil {
		return "", nil
	}
	return msg.Video.FileID, nil
}

// BotCommand: an entry in the bot's "/" command list.
type BotCommand struct {
	Command     string `json:"command"`
	Description string `json:"description"`
}

// SetCommands sets the "/" command list (languageCode "" — default for everyone).
func (c *Client) SetCommands(ctx context.Context, languageCode string, cmds []BotCommand) error {
	payload := map[string]any{"commands": cmds}
	if languageCode != "" {
		payload["language_code"] = languageCode
	}
	return c.call(ctx, "setMyCommands", payload, nil)
}

// SendReplyKeyboard shows buttons under the input field (always visible); a tap sends the button text.
func (c *Client) SendReplyKeyboard(ctx context.Context, chatID int64, text string, buttons [][]string) error {
	rows := make([][]map[string]string, 0, len(buttons))
	for _, r := range buttons {
		row := make([]map[string]string, 0, len(r))
		for _, b := range r {
			row = append(row, map[string]string{"text": b})
		}
		rows = append(rows, row)
	}
	return c.call(ctx, "sendMessage", map[string]any{
		"chat_id": chatID, "text": text,
		"reply_markup": map[string]any{"keyboard": rows, "resize_keyboard": true, "is_persistent": true},
	}, nil)
}
