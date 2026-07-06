# Stock Alert Go

A native Go macOS stock alert monitor. It watches one or more Yahoo Finance symbols, sends a Notification Center popup when a price drops below your configured threshold, and plays a sound.

## Features

- Multiple stock watches in one YAML config
- Native macOS notifications through `osascript`
- Sound alerts through `afplay`
- NSE market-hours filtering (9:15 AM to 3:30 PM IST, weekdays)
- Per-stock cooldown and recovery tracking to prevent alert spam
- `launchd` background service with a single compiled binary

## Requirements

- macOS
- Go 1.22 or newer

## Configuration

Edit `config.yaml`:

```yaml
poll_interval_seconds: 120
market_hours_only: true
alert_cooldown_minutes: 20
currency_label: "INR"
sound_file: "/System/Library/Sounds/Glass.aiff"
watches:
  - symbol: "ETERNAL.NS"
    threshold: 275
  - symbol: "ASIANPAINT.NS"
    threshold: 2500
```

Yahoo Finance symbol examples:

| Exchange | Format | Example |
|----------|--------|---------|
| NSE | `SYMBOL.NS` | `ASIANPAINT.NS` |
| BSE | `SYMBOL.BO` | `ETERNAL.BO` |
| US | `SYMBOL` | `AAPL` |

## Build

```bash
go build -o stock-alert .
```

## Run

```bash
# Single price check for all configured watches
./stock-alert --once

# Test a notification and sound using the first configured watch
./stock-alert --test-alert

# Run foreground monitor
./stock-alert
```

## Install Background Service

```bash
chmod +x install.sh
./install.sh
```

The launchd label is `com.stockalertgo.monitor`, separate from the earlier Python service.

## Service Commands

```bash
launchctl list | grep stockalertgo
launchctl unload ~/Library/LaunchAgents/com.stockalertgo.monitor.plist
launchctl load ~/Library/LaunchAgents/com.stockalertgo.monitor.plist
tail -f ~/Library/Logs/stock-alert-go.log
```

## macOS Notifications

If notifications do not appear, open **System Settings > Notifications** and enable notifications for the app that macOS shows after the first alert (often `osascript`, `Script Editor`, or the terminal app used to run the binary).
