# Capri

A personal desktop assistant with a face and a sarcastic-but-caring personality. Capri reminds you about your schedule, asks why you missed a task, and can add, move, or cancel events through a simple chat. Every calendar change asks for your confirmation first.

## What's in v1
- One chat for everything: conversation, missed tasks, and schedules, typed or spoken
- Reminders 15 minutes before an event, repeated until you respond
- Judging the reason for a missed task (excused or invalid), and your mood changes accordingly
- Scheduling to Google Calendar (optional), or stored locally if Google is not connected
- Conflict check for new events, with confirmation
- Dashboard (mood, streak, missed tasks, remaining requests) and chat history

## Requirements
- Windows 10 or 11 for the release build
- A free Groq API key from https://console.groq.com
- For development: Windows with WSL2 and Ubuntu

## Install and run (Windows release)
1. Download `Capri.exe` from the Releases page.
2. Create a Groq API key in the Groq console.
3. Create the file `%USERPROFILE%\.capri\config.json` with this content:
   ```json
   {"groq_api_key": "your_groq_key"}
   ```
4. Run `Capri.exe`. Windows SmartScreen may warn that the app is unsigned. Click **More info**, then **Run anyway**.

## Google Calendar (optional)
Without Google, schedules are saved locally and reminders still work. To connect Google, create a project in Google Cloud, enable the Google Calendar API, create an OAuth client of type Desktop app, and save the client secret file as `%USERPROFILE%\.capri\google_client.json`. Then choose **Connect Capri** from the menu.

## Telegram and away mode (optional)

Capri can contact you through Telegram. You can reply from Telegram the same way you do in the app, for example answering `yes` or `no` to a confirmation, or giving a reason for a missed task.

### Create a Telegram bot
1. Open Telegram, search for **@BotFather**, and send `/newbot`.
2. Follow the steps and save the **token** you receive.
3. Open your new bot, press **Start**, and send one message (for example `hello`).
4. Open `https://api.telegram.org/bot<TOKEN>/getUpdates` in a browser. Find the number inside `"chat":{"id":...}`. That is your chat id. Do not use the number inside `"from"`, because that is the bot's id.

Add these to `%USERPROFILE%\.capri\config.json`:
```json
{
  "groq_api_key": "your_groq_key",
  "telegram_token": "your_bot_token",
  "telegram_chat_id": 123456789
}
```
`telegram_chat_id` must be a number without quotes. Never share your token.

### Away mode
Turn away mode on with a normal sentence, for example:
- `I'm going out until 5pm`
- `I'm going out` (no time: it turns off automatically after 8 hours)

While away mode is on, Capri sends pending questions to Telegram every 5 minutes (a schedule confirmation or a reason for a missed task), up to 12 times. Sending stops when you answer. Turn it off with `I'm back`, or let it end automatically when the time passes.

This needs your laptop to stay on and not sleep. If the laptop is off or asleep, no messages are sent.

## Privacy
- What you type, in the app or in Telegram, along with a short conversation history, is sent to Groq for processing. Voice recordings are sent to Groq for transcription.
- Telegram messages and away-mode reminders go through the Telegram Bot API, only to the chat of the bot's owner. Capri only processes messages from the chat id in `config.json`.
- Data is stored on your computer in `%USERPROFILE%\.capri\`: the database, chat history, Google token, `config.json`, and the request counter.
- Anyone with your bot token can send and receive messages as that bot, so keep `config.json` safe and do not commit it to the repository.

## Development (WSL)
go test ./...
wails dev -tags webkit2_41
wails build -tags webkit2_41

In WSL, run `export GODEBUG=netdns=go+4` so connections to Google use IPv4.

## License
MIT. See [LICENSE](LICENSE).