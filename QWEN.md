# Dome Info Bot

## Project Overview

Dome Info Bot is a simple Telegram bot written in Go that provides user information when the `/start` command is issued. The bot retrieves and displays user details such as ID, first name, last name, username, and language code.

## Technologies Used

- **Go (Golang)**: Programming language used for the bot implementation
- **Telegram Bot API**: Interface for communicating with Telegram's messaging platform
- **go-telegram-bot-api/v5**: Go library for interacting with the Telegram Bot API

## Project Architecture

The project consists of a single file (`main.go`) that implements the entire bot functionality:

- Authentication with Telegram using a bot token from environment variables
- Message handling for the `/start` command
- User information retrieval and formatting
- Response sending back to the user

## Building and Running

### Prerequisites

1. Install Go (version 1.16 or later recommended)
2. Set up a Telegram bot and obtain a bot token from [@BotFather](https://t.me/BotFather) on Telegram
3. Export your bot token as an environment variable:

```bash
export TELEGRAM_BOT_TOKEN="your_bot_token_here"
```

### Building

To build the project, run:

```bash
go build -o dome-info-bot main.go
```

### Running

To run the bot directly:

```bash
go run main.go
```

Or run the compiled binary:

```bash
./dome-info-bot
```

### Dependencies

Install the required dependencies using Go modules:

```bash
go mod init dome-info-bot
go get github.com/go-telegram-bot-api/telegram-bot-api/v5
```

## Functionality

When a user sends the `/start` command to the bot:

1. The bot receives the command and extracts user information
2. Formats the user details (ID, first name, last name, username, language code)
3. Sends a formatted message back to the user containing their information

## Development Conventions

- Environment variables are used for configuration (specifically the bot token)
- Error handling follows Go conventions using the `log` package for fatal errors
- Structured logging is used for debugging and monitoring
- The code follows standard Go formatting and naming conventions

## Testing

Currently, there are no automated tests included in the project. For manual testing:

1. Start the bot using the running instructions above
2. Send the `/start` command to your bot via Telegram
3. Verify that the bot responds with your user information

## Deployment

To deploy this bot to a production environment:

1. Ensure the `TELEGRAM_BOT_TOKEN` environment variable is properly set on your deployment platform
2. Build the binary for your target platform
3. Run the binary in your production environment
4. Monitor logs for any errors or issues

## Language Preferences

When documenting or commenting on this project:
- Normal assistant messages and explanations should be in **Thai**
- Git commit messages must be in **English only**
- Technical artifacts like code blocks, CLI commands, file paths, stack traces, logs, JSON keys, and identifiers should remain unchanged
- Exact quoted text from users should be kept verbatim

Note: If higher-priority instructions require a different behavior, those should be followed instead.