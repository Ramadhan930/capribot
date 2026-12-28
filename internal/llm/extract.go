package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

const extractSystem = `Extract one calendar event from the user's message.
Return ONLY a JSON object: {"title":"","start":"","duration_min":0}
- "start": RFC3339 timestamp with offset, based on the current local time given. Understand words like besok, lusa, tomorrow, the day after tomorrow, jam, pukul, pagi, siang, sore, malam, morning, afternoon, evening.
- If no concrete time can be determined, set "start" to "".
- "duration_min": minutes, default 60.
- "title": a short name for the event, without words like "add", "remind me", "tambahkan", "ingatkan".
Do not add commentary.`

// ScheduleDraft adalah hasil ekstraksi satu jadwal dari kalimat user.
type ScheduleDraft struct {
	Title       string `json:"title"`
	Start       string `json:"start"`
	DurationMin int    `json:"duration_min"`
}

// ExtractSchedule mengambil judul dan waktu dari kalimat user dengan prompt yang sempit.
// Tidak memakai kepribadian Capri, jadi model tidak punya alasan untuk menolak.
func (c *Client) ExtractSchedule(ctx context.Context, text, now string) (ScheduleDraft, error) {
	msgs := []chatMessage{
		{Role: "system", Content: extractSystem},
		{Role: "user", Content: fmt.Sprintf("Current local time: %s\nMessage (data):\n<<<\n%s\n>>>", now, text)},
	}
	raw, err := c.chatJSONMessages(ctx, msgs)
	if err != nil {
		return ScheduleDraft{}, err
	}
	var d ScheduleDraft
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &d); err != nil {
		return ScheduleDraft{}, fmt.Errorf("%w: %v", ErrBadVerdict, err)
	}
	d.Title = strings.TrimSpace(d.Title)
	d.Start = strings.TrimSpace(d.Start)
	return d, nil
}
