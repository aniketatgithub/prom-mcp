# modelcontextprotocol/servers submission (CLOSED — do not submit)

Checked 2026-12-01: this repo no longer accepts server listings or submissions.

- CONTRIBUTING.md: "We accept issues, not pull requests." Pull requests from non-maintainers are closed with a pointer back to that document.
- "We don't accept: New server implementations. Publish them to the MCP Server Registry instead."
- "Server listings. The README's list of third-party servers has been retired in favor of the Registry."

prom-mcp is already listed on the MCP Registry (io.github.aniketatgithub/prom-mcp), which is the route the maintainers themselves point to. There is nothing to submit here — the registry listing is the submission.

Entry text (kept for reference only, was prepared 2026-10-09):

### prom-mcp
- **Repository:** https://github.com/aniketatgithub/prom-mcp
- **Description:** Prometheus MCP server for AI agents. Tools: `prom_query` (instant PromQL), `prom_alerts_explain` (active alerts joined with rule expressions and annotations), `prom_series_discover` (series existence checks). Single Go binary, zero dependencies, fixture-backed demo mode.
- **Install:** `go install github.com/aniketatgithub/prom-mcp@latest`, then `claude mcp add prom -- prom-mcp` with `PROM_URL` set.
