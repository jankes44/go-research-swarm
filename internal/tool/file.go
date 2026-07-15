package tool

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type FileOps struct {
	workspaceDir string
}

func NewFileOps(workspaceDir string) *FileOps {
	os.MkdirAll(workspaceDir, 0755)
	return &FileOps{workspaceDir: workspaceDir}
}

// ReadFileTool reads files from workspace
type ReadFileTool struct {
	ops *FileOps
}

func NewReadFileTool(ops *FileOps) *ReadFileTool {
	return &ReadFileTool{ops: ops}
}

func (t *ReadFileTool) Name() string {
	return "read_file"
}

func (t *ReadFileTool) Description() string {
	return "Read text content from a file in the workspace"
}

func (t *ReadFileTool) Parameters() map[string]ParameterSpec {
	return map[string]ParameterSpec{
		"filename": {
			Type:        "string",
			Description: "The filename to read (without path)",
			Required:    true,
		},
	}
}

func (t *ReadFileTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	filename, ok := args["filename"].(string)
	if !ok {
		return "", fmt.Errorf("filename parameter must be a string")
	}

	// Prevent path traversal
	clean := filepath.Clean(filename)
	if filepath.IsAbs(clean) || strings.Contains(clean, "..") {
		return "", fmt.Errorf("path traversal not allowed")
	}

	path := filepath.Join(t.ops.workspaceDir, clean)
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// WriteFileTool writes files to workspace
type WriteFileTool struct {
	ops *FileOps
}

func NewWriteFileTool(ops *FileOps) *WriteFileTool {
	return &WriteFileTool{ops: ops}
}

func (t *WriteFileTool) Name() string {
	return "write_file"
}

func (t *WriteFileTool) Description() string {
	return "Write text content to a file in the workspace"
}

func (t *WriteFileTool) Parameters() map[string]ParameterSpec {
	return map[string]ParameterSpec{
		"filename": {
			Type:        "string",
			Description: "The filename to write (without path)",
			Required:    true,
		},
		"content": {
			Type:        "string",
			Description: "The content to write to the file",
			Required:    true,
		},
	}
}

func (t *WriteFileTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	filename, ok := args["filename"].(string)
	if !ok {
		return "", fmt.Errorf("filename parameter must be a string")
	}

	content, ok := args["content"].(string)
	if !ok {
		return "", fmt.Errorf("content parameter must be a string")
	}

	// Prevent path traversal
	clean := filepath.Clean(filename)
	if filepath.IsAbs(clean) || strings.Contains(clean, "..") {
		return "", fmt.Errorf("path traversal not allowed")
	}

	path := filepath.Join(t.ops.workspaceDir, clean)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", err
	}

	return fmt.Sprintf("File written successfully: %s", filename), nil
}
