# snip 📋

A fast, minimal clipboard manager for the terminal.

## Features

- **Persistent History**: Clipboard items are stored locally in `~/.snip/history.json`
- **Quick Access**: View your last copied item or browse recent clips
- **Fuzzy Search**: Find clips by searching through content
- **Copy by ID**: Quickly re-copy any item from your history
- **Watch Mode**: Daemon mode that automatically saves clipboard changes
- **Clean Display**: Auto-truncates long clips with timestamps
- **Zero Dependencies**: Single binary with no external runtime dependencies

## Installation

### Download Binary

Download the latest release from the [releases page](https://github.com/isIbra/snip/releases).

### Build from Source

```bash
git clone https://github.com/isIbra/snip.git
cd snip
go build -o snip
```

## Usage

### View Last Copied Item
```bash
snip
# or
snip last
```

### List Recent Clips
```bash
# Show last 20 clips (default)
snip list

# Show more clips
snip list -n 50
```

### Search Through History
```bash
snip search "todo"
snip search "meeting notes"
```

### Copy Previous Item
```bash
# Copy item with ID 123 back to clipboard
snip copy 123
```

### Clear History
```bash
snip clear
```

### Watch Mode (Daemon)
```bash
# Continuously watch clipboard and save changes
snip watch
```

## Example Output

```bash
$ snip list
[15] 14:32 Fix clipboard manager bug in main.go
[14] 14:30 https://github.com/isIbra/snip
[13] 14:28 Remember to update documentation
[12] 14:25 package main import ( "fmt" "os" )
[11] 14:23 Meeting at 3pm tomorrow
```

## Storage

Clipboard history is stored in:
- **Windows**: `%USERPROFILE%\.snip\history.json`
- **macOS/Linux**: `~/.snip/history.json`

The history file is a simple JSON format that you can inspect or backup as needed. The tool automatically maintains up to 1000 recent items.

## Privacy & Security

- All data is stored locally on your machine
- No network connections or external services
- No data is shared or transmitted anywhere
- You have full control over your clipboard history

## Contributing

1. Fork the repository
2. Create your feature branch: `git checkout -b feature/amazing-feature`
3. Commit your changes: `git commit -m 'Add amazing feature'`
4. Push to the branch: `git push origin feature/amazing-feature`
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Related Tools

If you're looking for more advanced clipboard management:
- [CopyQ](https://hluk.github.io/CopyQ/) - Cross-platform clipboard manager with GUI
- [Ditto](https://ditto-cp.sourceforge.io/) - Windows clipboard manager
- [Clipy](https://clipy-app.com/) - macOS clipboard manager

## Why Another Clipboard Manager?

Most clipboard managers are GUI applications with lots of features you might not need. `snip` is designed for developers and terminal users who want:
- Fast command-line access
- Simple, reliable operation
- No bloat or unnecessary features
- Easy integration into scripts and workflows