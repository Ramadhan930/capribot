package llm

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestLiveJudge(t *testing.T) {
	key := os.Getenv("GROQ_API_KEY")
	if key == "" {
		t.Skip("GROQ_API_KEY tidak diset")
	}
	if os.Getenv("CAPRI_LIVE") != "1" {
		t.Skip("set CAPRI_LIVE=1 untuk menjalankan tes ini (memakai kuota Groq)")
	}
	model := os.Getenv("CAPRI_MODEL")
	if model == "" {
		model = "openai/gpt-oss-20b"
	}
	c, err := NewClient(key, model)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cases := []JudgeInput{
		{Task: "Morning meeting at 9", Reason: "I have a fever and I'm going to the doctor", Mood: "netral", Lang: "en"},
		{Task: "Morning meeting at 9", Reason: "I'm just lazy, I don't feel like it", Mood: "marah", Lang: "en"},
	}
	for _, in := range cases {
		v, err := c.Judge(ctx, in)
		if err != nil {
			t.Fatalf("judge gagal untuk %q: %v", in.Reason, err)
		}
		t.Logf("alasan=%q -> valid=%v type=%s respons=%q", in.Reason, v.Valid, v.ReasonType, v.Response)
	}
}
