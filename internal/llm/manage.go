package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

const manageSystem = `Extract one calendar change from the user's message.
Return ONLY a JSON object: {"action":"cancel|reschedule|none","target":"","start":"","duration_min":0}
- "cancel": the user wants an existing event deleted.
- "reschedule": the user wants an existing event moved to a new time.
- "none": anything else.
- "target": a short keyword or name of the existing event, without verbs like delete, cancel, reschedule, move, hapus, batalkan, geser, pindahkan. Empty if unclear.
- "start": only for reschedule, the NEW start as RFC3339 with offset, based on the current local time given. Empty if no time is given. Empty for cancel.
- "duration_min": only for reschedule, minutes. 0 means keep the original length.
Understand Indonesian and English, and words like besok, lusa, tomorrow, pagi, siang, sore, malam, jam, pukul.
Do not add commentary.`

// ManageDraft adalah hasil ekstraksi satu perubahan jadwal dari kalimat user.
type ManageDraft struct {
	Action      string `json:"action"`
	Target      string `json:"target"`
	Start       string `json:"start"`
	DurationMin int    `json:"duration_min"`
}

// ExtractManage mengambil aksi, target, dan waktu baru dengan prompt yang sempit.
func (c *Client) ExtractManage(ctx context.Context, text, now string) (ManageDraft, error) {
	msgs := []chatMessage{
		{Role: "system", Content: manageSystem},
		{Role: "user", Content: fmt.Sprintf("Current local time: %s\nMessage (data):\n<<<\n%s\n>>>", now, text)},
	}
	raw, err := c.chatJSONMessages(ctx, msgs)
	if err != nil {
		return ManageDraft{}, err
	}
	var d ManageDraft
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &d); err != nil {
		return ManageDraft{}, fmt.Errorf("%w: %v", ErrBadVerdict, err)
	}
	switch d.Action {
	case "cancel", "reschedule":
	default:
		d.Action = "none"
	}
	d.Target = strings.TrimSpace(d.Target)
	d.Start = strings.TrimSpace(d.Start)
	return d, nil
}
