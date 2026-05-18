# go_inner_pck

A minimal cross-platform CLI tool written in Go.

## Install

### From source

```bash
git clone https://github.com/maurojosedmjr/goinnerpck.git
cd goinnerpck
go build -o go_inner_pck .
```

### Download pre-built binary

Grab the latest release for your platform from the [Releases](https://github.com/maurojosedmjr/goinnerpck/releases) page.

| Platform       | File                                   |
|----------------|----------------------------------------|
| Linux (amd64)  | `go_inner_pck-linux-amd64`            |
| Linux (arm64)  | `go_inner_pck-linux-arm64`            |
| macOS (Intel)  | `go_inner_pck-darwin-amd64`           |
| macOS (Apple)  | `go_inner_pck-darwin-arm64`           |
| Windows        | `go_inner_pck-windows-amd64.exe`      |

## Usage

```
go_inner_pck <command> [flags]

Commands:
  print       Print the inner package message
  help        Show help

Flags:
  --help, -h  Show help for a command
```

### Examples

```bash
# Show help
go_inner_pck --help

# Print message
go_inner_pck print

# Help for print command
go_inner_pck print --help
```

## License

MIT
