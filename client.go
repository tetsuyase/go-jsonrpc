package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type RPCReq struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
	ID      int         `json:"id"`
}
type RPCRes struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	ID int `json:"id"`
}

func call(method string, params any, id int) (*RPCRes, error) {
	reqBody, _ := json.Marshal(RPCReq{JSONRPC: "2.0", Method: method, Params: params, ID: id})
	resp, err := http.Post("http://localhost:8090/rpc", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var res RPCRes
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	return &res, nil
}

func main() {
	// ping
	if res, err := call("ping", nil, 1); err == nil {
		fmt.Println("ping:", string(res.Result))
	}

	// add
	params := map[string]int{"a": 7, "b": 5}
	res, err := call("add", params, 2)
	if err != nil {
		panic(err)
	}
	fmt.Println("add result:", string(res.Result)) // => 12
}
