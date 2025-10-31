package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// Document Store
var openDocs = map[string]string{}

func main() {
	for {
		var contentLength int
		_, err := fmt.Fscanf(os.Stdin, "Content-Length: %d\r\n\r\n", &contentLength)
		if err != nil {
			if err == io.EOF {
				return
			}
			fmt.Fprintln(os.Stderr, "Header read error:", err)
			return
		}

		body := make([]byte, contentLength)
		_, err = io.ReadFull(os.Stdin, body)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Body read error:", err)
			return
		}

		var msg Message
		if err := json.Unmarshal(body, &msg); err != nil {
			fmt.Fprintln(os.Stderr, "Invalid JSON:", err)
			continue
		}

		handleMessage(msg)
	}
}

// Handler
func handleMessage(msg Message) {
	switch msg.Method {

	case "initialize":
		sendResponse(msg, map[string]interface{}{
			"capabilities": map[string]interface{}{
				"hoverProvider":      true,
				"completionProvider": map[string]interface{}{},
				"textDocumentSync":   1,
			},
		})

	case "textDocument/hover":
		sendResponse(msg, Hover{Contents: "Hover from Mini Go LSP"})

	case "textDocument/completion":
		items := []CompletionItem{
			{Label: "printHello", Kind: KINDFUNCTION},
			{Label: "printWorld", Kind: KINDFUNCTION},
			{Label: "myVariable", Kind: KINDVARIABLE},
			{Label: "sayHi()", Kind: KINDMETHOD},
		}

		sendResponse(msg, CompletionList{IsIncomplete: false, Items: items})

	case "textDocument/didOpen":
		handleDidOpen(msg)

	case "textDocument/didChange":
		handleDidChange(msg)

	case "initialized":
		return

	default:
		fmt.Fprintf(os.Stderr, "Unhandled method: %s\n", msg.Method)
	}
}

// Handle didOpen
func handleDidOpen(msg Message) {
	var params struct {
		TextDocument struct {
			URI  string `json:"uri"`
			Text string `json:"text"`
		} `json:"textDocument"`
	}
	json.Unmarshal(msg.Params, &params)
	openDocs[params.TextDocument.URI] = params.TextDocument.Text
	analyzeAndPublishDiagnostics(params.TextDocument.URI, params.TextDocument.Text)
}

// Handle didChange
func handleDidChange(msg Message) {
	var params struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		ContentChanges []struct {
			Text string `json:"text"`
		} `json:"contentChanges"`
	}
	json.Unmarshal(msg.Params, &params)
	if len(params.ContentChanges) > 0 {
		text := params.ContentChanges[0].Text
		openDocs[params.TextDocument.URI] = text
		analyzeAndPublishDiagnostics(params.TextDocument.URI, text)
	}
}

// Analyze Code
func analyzeAndPublishDiagnostics(uri, text string) {
	lines := strings.Split(text, "\n")
	var diags []Diagnostic
	for i, line := range lines {
		if strings.Contains(line, "TODO") {
			start := strings.Index(line, "TODO")
			end := start + len("TODO")
			diags = append(diags, Diagnostic{
				Range: Range{
					Start: Position{Line: i, Character: start},
					End:   Position{Line: i, Character: end},
				},
				Severity: 2, // Warning
				Source:   "mini-lsp",
				Message:  "Found TODO comment",
			})
		}
	}

	params := PublishDiagnosticsParams{
		URI:         uri,
		Diagnostics: diags,
	}

	notify("textDocument/publishDiagnostics", params)
}

// Send JSON-RPC Response
func sendResponse(req Message, result interface{}) {
	if req.ID == nil {
		return
	}
	resp := Response{
		JsonRPC: "2.0",
		ID:      *req.ID,
		Result:  result,
	}
	data, _ := json.Marshal(resp)
	fmt.Printf("Content-Length: %d\r\n\r\n%s", len(data), data)
}

// Send Notification (Server → Client)
func notify(method string, params interface{}) {
	msg := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
	}
	data, _ := json.Marshal(msg)
	fmt.Printf("Content-Length: %d\r\n\r\n%s", len(data), data)
}
