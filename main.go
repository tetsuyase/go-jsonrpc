package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
)

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      any             `json:"id,omitempty"`
}
type Response struct {
	JSONRPC string    `json:"jsonrpc"`
	Result  any       `json:"result,omitempty"`
	Error   *ErrorObj `json:"error,omitempty"`
	ID      any       `json:"id,omitempty"`
}
type ErrorObj struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type AddParams struct {
	A int `json:"a"`
	B int `json:"b"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/rpc", rpcHandler)

	log.Println("JSON-RPC 2.0 server on :8090 /rpc")
	log.Fatal(http.ListenAndServe(":8090", mux))
}

func rpcHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, nil, -32700, "Parse error") // JSON parse error
		return
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		writeError(w, req.ID, -32600, "Invalid Request")
		return
	}

	ctx := r.Context()
	res := dispatch(ctx, &req)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(res)
}

func dispatch(ctx context.Context, req *Request) *Response {
	switch req.Method {
	case "add":
		var p AddParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return &Response{JSONRPC: "2.0", Error: &ErrorObj{-32602, "Invalid params"}, ID: req.ID}
		}
		return &Response{JSONRPC: "2.0", Result: p.A + p.B, ID: req.ID}

	case "ping":
		return &Response{JSONRPC: "2.0", Result: "pong", ID: req.ID}

	default:
		return &Response{JSONRPC: "2.0", Error: &ErrorObj{-32601, "Method not found"}, ID: req.ID}
	}
}

func writeError(w http.ResponseWriter, id any, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(Response{
		JSONRPC: "2.0",
		Error:   &ErrorObj{Code: code, Message: msg},
		ID:      id,
	})
}
