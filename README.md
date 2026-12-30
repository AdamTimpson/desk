# Desk

A personal dashboard built with [Wails v3](https://v3.wails.io/) and vanilla JS. Displays a collection of at-a-glance widgets in a single fullscreen window — clocks, weather, tasks, news, system stats, and more.

## Widgets

| Widget | Description |
|---|---|
| **World Clocks** | Current time across multiple timezones |
| **Month Countdown** | Days remaining in the current month |
| **Task Progress** | Completed vs remaining task count with chart |
| **Weather** | Current conditions, temperature range and humidity |
| **Random Quote** | Rotating quote with attribution |
| **Wikipedia Article** | Random article summary with read more link |
| **Reddit Posts** | Top posts from selected subreddits |
| **Hacker News** | Top 5 stories |
| **Disk Usage** | Usage breakdown across key paths |
| **System Monitor** | CPU and RAM usage |
| **Tarball Creator** | Drag and drop files to create a `.tgz` archive |

## Stack

- **Backend** — Go, Wails v3
- **Frontend** — HTML, CSS, vanilla JS (no framework)

## Getting Started

```sh
wails3 dev
```

Runs the app in development mode with hot reload.

```sh
wails3 build
```

Produces a production binary in `build/`.

## Project Structure

```
.
├── main.go              # App entry point, window config
├── weatherservice.go    # Weather backend service
├── frontend/
│   ├── index.html       # Layout and styles
│   └── src/
│       └── main.js      # Frontend logic
└── build/               # Compiled output
```

## Configuration

Window size is set to `1200×800` in `main.go`. The layout is a fixed 4-column grid sized to fill the window exactly — if you resize the window, adjust `grid-template-rows` in `index.html` accordingly.
