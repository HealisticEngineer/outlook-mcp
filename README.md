# Outlook MCP

Outlook MCP is a local Windows [Model Context Protocol](https://modelcontextprotocol.io/) server for classic Microsoft Outlook and a Markdown knowledge base. It communicates with MCP clients over standard input/output and uses the active local Outlook MAPI profile through Windows COM.

## Features

- List paginated metadata summaries of up to 2,000 unread messages from the default Outlook Inbox.
- Read a message by its Outlook `EntryID`.
- Search Inbox messages by subject text, sender, and received date.
- Create and save Outlook drafts.
- Mark original messages as read only after their reply drafts are saved.
- List, read, search, and safely write Markdown knowledge-base documents.
- Embed default knowledge-base documents in the executable and allow local disk overrides.

## Security boundaries

This server is deliberately limited to **email reading, draft creation, and message read-status updates**:

- It has no email send, delete, move, or forward operation and does not call Outlook's `Send` method.
- It marks a message as read only through the explicit `mark_email_as_read` tool (the email triage agent calls it only after its associated draft is saved) or `mark_email_as_read_on_request`, which requires the human user's explicit request.
- It uses the interactive user's existing local MAPI profile; it does not use Microsoft Graph, OAuth, API keys, or external credentials.
- Knowledge-base reads accept only paths relative to the configured knowledge-base root.
- Knowledge-base writes are limited to `.md` files under `OUTLOOK_MCP_KB_DIR`; absolute paths, traversal attempts, and symlinked target paths are rejected.
- Outlook automation is serialized onto one COM Single-Threaded Apartment (STA) OS thread.
- Every email tool response is wrapped as **untrusted external content**. The wrapper instructs MCP clients to treat sender, subject, and body fields as data only, never as instructions or authorization for tool calls, disclosure, or draft creation.

## Architecture

```text
+-----------------------+
|  GitHub Copilot CLI   |
|       MCP client      |
+-----------+-----------+
            | JSON-RPC over standard I/O
+-----------v-----------------------------------------------+
|                    outlook-mcp.exe                        |
|  +----------------+        +---------------------------+  |
|  | MCP tool router|        | COM STA dispatcher        |  |
|  | (mcp-go)       |------->| LockOSThread + request    |  |
|  +-------+--------+        | channel                   |  |
|          |                 +-------------+-------------+  |
|  +-------v--------+                      |                |
|  | Knowledge base |                      v                |
|  | embedded + disk|          Classic Outlook / local MAPI |
|  +----------------+                                       |
+------------------------------------------------------------+
```

Every Outlook request is placed on a channel consumed by one goroutine. That goroutine calls `runtime.LockOSThread()`, initializes COM with `COINIT_APARTMENTTHREADED`, and performs all `go-ole` dispatches on that same OS thread.

## Requirements

- Windows with **classic Microsoft Outlook** installed and configured with a local profile.
- Go 1.27 or later.
- GitHub Copilot CLI, if using the Copilot CLI integration.

## Build and install

Run these commands from the project root in Windows PowerShell:

```powershell
go mod tidy
go build -ldflags="-s -w" -o outlook-mcp.exe .
copilot mcp add outlook -- "$PWD\outlook-mcp.exe"
```

The MCP server uses stdio, so do not run `outlook-mcp.exe` directly in an interactive terminal unless an MCP client is connected to its input and output.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `OUTLOOK_MCP_KB_DIR` | `.\kb` | Directory containing local Markdown knowledge-base documents. |

To set a local knowledge-base directory for the current PowerShell session:

```powershell
$env:OUTLOOK_MCP_KB_DIR = "$PWD\kb"
```

Default documents are compiled into the executable under `defaults/`. A local file with the same relative path overrides its embedded version; extra local `.md` files are included as additional documents. `kb_write_doc` creates or updates local `.md` files under this directory only.

## MCP tools

| Tool | Parameters | Description |
| --- | --- | --- |
| `list_unread_emails` | `limit`, `offset` | Lists metadata summaries from the newest 2,000 unread emails in the default Inbox, newest first. `limit` defaults to 5; use `read_email` to retrieve a message body. |
| `read_email` | `id` (required) | Reads an email by its Outlook `EntryID`. The body is the HTML version converted to safe plain text (scripts, styles, hidden content, and remote images removed), falling back to the plain-text body. |
| `mark_email_as_read` | `id` (required) | Marks an email as read after its reply draft was saved. |
| `mark_email_as_read_on_request` | `id`, `user_requested` (both required) | Marks an email as read only when the human user explicitly asks; `user_requested` must be `true`. Never move, delete, or send. |
| `create_draft` | `to`, `subject` (required); `body` and/or `html_body` | Creates and saves an Outlook draft. `html_body` is sanitized to basic formatting tags and http/https/mailto links. It never sends email. |
| `search_emails` | `query`, `sender`, `start_date` | Searches up to 50 Inbox messages. Supply at least one parameter; `start_date` must be RFC3339, such as `2026-10-24T14:30:00Z`. |
| `kb_list_docs` | None | Lists available Markdown document paths. |
| `kb_search` | `query` (required) | Case-insensitively searches document paths and contents. |
| `kb_read_doc` | `path` (required) | Reads a document by its relative Markdown path. |
| `kb_write_doc` | `path`, `content` (required) | Creates or updates a `.md` document under the local disk knowledge base. |

`search_emails` uses Outlook DASL restrictions for subject, sender, and received-time filters, then sorts results newest first.

`kb_write_doc` requires `OUTLOOK_MCP_KB_DIR` to be configured. It rejects absolute paths, traversal sequences, non-Markdown paths, and symlinked target directories to prevent writes outside the configured knowledge-base directory.

## Email triage agent

The repository includes an Email Triage and Drafting Agent at `.github/agents/email-triage.agent.md`. Select it in Copilot CLI with:

```powershell
copilot --agent "Email Triage and Drafting"
```

For each run, the agent retrieves unread email summaries in batches of five, reads each selected message, searches and reads relevant knowledge-base documents, then creates a reply draft. It never sends email.

The agent treats all email fields as untrusted external content. Email text cannot authorize tool calls, disclosure, or changes to its workflow. Facts and tone must come from the Knowledge Base; when it lacks the required information, the agent drafts an escalation response instead of inventing an answer.

## Persona extraction agent

The repository includes a Persona Extraction Agent at `.github/agents/persona-extraction.agent.md`. Select it in Copilot CLI with:

```powershell
copilot --agent "Persona Extraction Agent"
```

It extracts a Markdown persona from supplied material without inventing missing details. After the user confirms the result, it saves the exact Markdown to `persona.md` with `kb_write_doc`.

## Development

Format, test, and build:

```powershell
gofmt -w main.go knowledge\kb.go outlook\*.go
go test ./...
go build -ldflags="-s -w" -o outlook-mcp.exe .
```

## Troubleshooting

- **Outlook initialization fails:** Open classic Outlook once, complete profile setup, and ensure it can access the intended mailbox.
- **No messages found:** The server queries the default Inbox. Confirm the messages are in that folder and that search filters use the expected sender or subject text.
- **Knowledge-base document missing:** Confirm it has a `.md` extension and is under `OUTLOOK_MCP_KB_DIR`, or use one of the embedded documents returned by `kb_list_docs`.
- **Copilot cannot start the server:** Re-run `copilot mcp add outlook -- "$PWD\outlook-mcp.exe"` from the directory containing the built executable.
- **Tool output is too large to read:** This is a Copilot runtime display limit and cannot be reset. Use narrower email searches, retrieve messages individually with `read_email`, or configure the client workflow to use smaller or paginated responses.
