package main

import (
	"bytes"
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type archiveToolInput struct {
	Path   string `json:"path" jsonschema:"absolute path of the local file or directory to archive"`
	Remote string `json:"remote,omitempty" jsonschema:"rclone remote name configured for Proton Drive (default: protondrive)"`
	Dest   string `json:"dest,omitempty" jsonschema:"destination path within Proton Drive (default: /)"`
	DryRun bool   `json:"dry_run,omitempty" jsonschema:"preview the transfer without uploading anything"`
}

type archiveToolOutput struct {
	Log string `json:"log" jsonschema:"combined rclone output from the operation"`
}

func handleArchiveTool(_ context.Context, _ *mcp.CallToolRequest, in archiveToolInput) (*mcp.CallToolResult, archiveToolOutput, error) {
	p := archiveParams{
		Src:    in.Path,
		Remote: valueOr(in.Remote, "protondrive"),
		Dest:   valueOr(in.Dest, "/"),
		DryRun: in.DryRun,
	}

	var buf bytes.Buffer
	err := archiveFile(p, &buf, &buf)
	out := archiveToolOutput{Log: buf.String()}
	if err != nil {
		return nil, out, fmt.Errorf("%w", err)
	}
	return nil, out, nil
}

type checkSetupToolInput struct {
	Remote string `json:"remote,omitempty" jsonschema:"rclone remote name to check (default: protondrive)"`
}

type checkSetupToolOutput struct {
	Status string `json:"status" jsonschema:"human-readable setup status"`
}

func handleCheckSetupTool(_ context.Context, _ *mcp.CallToolRequest, in checkSetupToolInput) (*mcp.CallToolResult, checkSetupToolOutput, error) {
	var buf bytes.Buffer
	err := doctorCheck(valueOr(in.Remote, "protondrive"), &buf)
	out := checkSetupToolOutput{Status: buf.String()}
	if err != nil {
		return nil, out, fmt.Errorf("%w", err)
	}
	return nil, out, nil
}

func valueOr(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

// runMCPServer starts archivum as an MCP server over stdio, for use as a
// Claude Desktop MCP server entry. Nothing but the MCP JSON-RPC protocol may
// touch stdout in this mode.
func runMCPServer(args []string) error {
	server := mcp.NewServer(&mcp.Implementation{Name: "archivum", Version: "0.1.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "archive_file",
		Description: "Archive a local file or directory to Proton Drive via rclone.",
	}, handleArchiveTool)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "check_setup",
		Description: "Check that rclone is installed and the Proton Drive remote is configured.",
	}, handleCheckSetupTool)

	return server.Run(context.Background(), &mcp.StdioTransport{})
}
