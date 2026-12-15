# Installing prom-mcp (for AI assistants)

prom-mcp is a local stdio MCP server. It needs no API keys and talks only
to the user's Prometheus.

## Steps

1. Install the binary (Go 1.23+):

   ```bash
   go install github.com/aniketatgithub/prom-mcp@latest
   ```

   No Go toolchain? Download the MCPB bundle or plain binary for the
   platform from https://github.com/aniketatgithub/prom-mcp/releases

2. Verify it runs, with no Prometheus needed:

   ```bash
   prom-mcp demo
   ```

3. Add it to the MCP client config as a stdio server:

   ```json
   {
     "mcpServers": {
       "prom": {
         "command": "prom-mcp",
         "env": { "PROM_URL": "http://localhost:9090" }
       }
     }
   }
   ```

   Ask the user for their Prometheus URL if it is not
   `http://localhost:9090`. `PROM_TOKEN` is optional, only for
   auth-protected Prometheus. `PROM_TIMEOUT` is optional (e.g. `30s`).

4. Confirm the client lists 5 tools: `prom_query`, `prom_query_range`,
   `prom_alerts_explain`, `prom_label_values`, `prom_series_discover`.
