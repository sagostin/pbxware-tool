# PBXware Deployment Automation Tool

A Go TUI/CLI tool for automating tenant provisioning on Bicom PBXware systems.

## Features

- **TUI Mode**: Interactive wizards for all operations
- **Tenant Management**: Create tenants from template, auto-calculate channels
- **Extension Management**: Create single, bulk range, or CSV import
- **DID Import**: Bulk import DIDs from CSV with routing configuration
- **Extension Settings**: Copy settings between extensions
- **Object Duplication**: Duplicate IVRs, Ring Groups (TUI)

## Installation

```bash
cd pbx-deploy
go build -o pbx-deploy .
```

## Configuration

Set environment variables:
```bash
export PBX_HOST="https://your-pbxware-server.com"
export PBX_API_KEY="your-api-key"
```

Or create `~/.pbx-deploy.yaml`:
```yaml
host: https://your-pbxware-server.com
api_key: your-api-key
```

## Usage

### TUI Mode (Interactive)
```bash
./pbx-deploy
./pbx-deploy -v  # Verbose mode for debugging
```

### CLI Commands

#### Tenant Management
```bash
# List all tenants
./pbx-deploy tenant list

# Create new tenant (clones from template 700)
./pbx-deploy tenant create --name "Company XYZ" --users 50
```

#### Extension Management
```bash
# List extensions for a tenant
./pbx-deploy extension list --tenant 9

# Create single extension from template
./pbx-deploy extension create --tenant 9 --ext 200 --name "John Doe" --email "john@example.com" --template 100

# Create range of extensions (bulk/dummy)
./pbx-deploy extension create-range --tenant 9 --start 200 --end 210 --template 100 --prefix "Extension"

# Import extensions from CSV
./pbx-deploy extension import --tenant 9 --file users.csv --template 100

# Copy settings between extensions
./pbx-deploy extension copy-settings --tenant 9 --from 100 --to 101,102,103
```

#### DID Management
```bash
# List DIDs for a tenant
./pbx-deploy did list --tenant 9

# Import DIDs from CSV
./pbx-deploy did import --file numbers.csv --tenant 9
```

### CSV Formats

**Extension CSV** (`ext,first_name,last_name,email`):
```csv
ext,first_name,last_name,email
200,John,Doe,john@example.com
201,Jane,Smith,jane@example.com
```
> Email is optional - generates `ext{number}@placeholder.local` if missing

**DID CSV**:
```csv
Srv/Tenant-ID,TrunkIDs,DID,DestType,Destination,DID-Disabled,DID-IDs
9,99,5551234567,0,100,0,
9,99,5551234568,0,101,0,
```

## TUI Menu Structure

```
Main Menu
├── Create New Tenant
├── Extension Management
│   ├── Create Single Extension
│   ├── Create Extension Range
│   ├── Import Extensions from CSV
│   └── Copy Extension Settings
├── Duplicate Object (IVR/ERG/Voicemail)
├── Copy Extension Settings
├── Import DIDs
├── List Tenants
└── Exit
```

## Project Structure

```
pbx-deploy/
├── main.go              # Entry point
├── cmd/                 # CLI commands
│   ├── root.go          # Root command + TUI launch
│   ├── tenant.go        # tenant list/create
│   ├── did.go           # did list/import
│   └── extension.go     # extension create/import/list/copy-settings
├── internal/
│   ├── client/          # PBXware API client
│   ├── tui/             # Bubble Tea TUI components
│   └── workflows/       # Business logic
└── config/              # Example config files
```

## Template Tenant

New tenants clone settings from **DEFAULT TEMPLATE (code 700)**. The tool looks up the template by code, not ID.

Channel limits are calculated based on user count:

| Setting | Formula |
|---------|---------|
| Remote Channels | = user count |
| Local Channels | = user count + 5 |
| Conferences | = user count + 5 |
| Queues | = user count + 5 |
| Auto Attendants | = user count + 5 |
| DAHDI | = 0 |

## Template Extension

Extensions are created from a template (default: extension 100). The following settings are copied:
- Voicemail, VM password
- Call forwarding (always, busy, no-answer)
- Call recording, DND, Call waiting

## Verbose Mode

Use `-v` flag for detailed API debugging:
```bash
./pbx-deploy -v tenant list
./pbx-deploy -v extension create --tenant 9 --ext 200 --name "Test" --email "test@example.com"
```

## Documentation

See [PBXware-API-Documentation](../PBXware-API-Documentation/) for API reference.
