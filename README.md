# archivum

A small CLI, and MCP server, for archiving files to Proton Drive.

Proton does not publish an official Drive CLI or API. `archivum` shells out
to [rclone](https://rclone.org/), which has a community-maintained
`protondrive` backend, rather than depending on any of the unverified
third-party "Proton Drive CLI" projects floating around GitHub.

## Setup

1. Install rclone: https://rclone.org/downloads/
2. Configure a Proton Drive remote:

   ```
   rclone config
   ```

   Choose "New remote", name it `protondrive`, and pick the `Proton Drive`
   storage type. You'll be prompted for your Proton email/password (and 2FA
   or mailbox password if applicable).

3. Verify the setup:

   ```
   go run . doctor
   ```

## Usage

```
archivum archive [--remote=NAME] [--dest=PATH] [--dry-run] <file-or-directory>
```

Examples:

```
# Archive a single file to the root of Proton Drive
archivum archive report.pdf

# Archive a directory into a specific folder
archivum archive ./photos --dest=/Archives/2026

# Preview what would be uploaded without transferring anything
archivum archive ./photos --dest=/Archives/2026 --dry-run
```

## Using it as an MCP server in Claude Desktop

archivum can run as an [MCP](https://modelcontextprotocol.io/) server over
stdio, exposing two tools: `archive_file` and `check_setup`.

1. Build a binary:

   ```
   go build -o archivum .
   ```

2. Add it to Claude Desktop's config
   (`~/Library/Application Support/Claude/claude_desktop_config.json` on
   macOS, `%APPDATA%\Claude\claude_desktop_config.json` on Windows):

   ```json
   {
     "mcpServers": {
       "archivum": {
         "command": "/absolute/path/to/archivum",
         "args": ["mcp"]
       }
     }
   }
   ```

3. Restart Claude Desktop. It will list `archive_file` (archive a local file
   or directory to Proton Drive) and `check_setup` (verify rclone and the
   remote are configured) as available tools.

The rclone setup steps above still apply — the MCP server shells out to the
same `rclone` binary and remote, it does not need or store Proton
credentials itself.

## Security notes

- Your Proton credentials are entered directly into `rclone config` and
  stored (encrypted, with an optional config password) by rclone itself —
  `archivum` never sees or stores them.
- rclone's `protondrive` backend is community-maintained and labeled
  **Tier 4 / Experimental** by the rclone project, since Proton does not
  publish an official Drive API. It works well in practice but is not an
  officially supported integration.
- Be skeptical of other "Proton Drive CLI" tools you find online that ask
  for your Proton password directly — verify provenance before trusting one
  with your credentials.
