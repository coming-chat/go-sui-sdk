package client

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type batchResponseBody string

func (body batchResponseBody) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
}

func TestBatchCallRejected(t *testing.T) {
	body := batchResponseBody(`{"jsonrpc":"2.0","id":null,"error":{"code":-32600,"message":"batch requests unsupported","data":"limit"}}`)
	c, err := DialWithClient("http://example.test", &http.Client{Transport: body})
	if err != nil {
		t.Fatal(err)
	}
	batch := []BatchElem{{Method: "test", Result: new(int)}}
	err = c.BatchCall(batch)
	var rpcErr *jsonError
	if !errors.As(err, &rpcErr) || rpcErr.Code != -32600 || rpcErr.Message != "batch requests unsupported" || rpcErr.Data != "limit" {
		t.Fatalf("want the batch-level JSON-RPC error, got %v", err)
	}
	if batch[0].Error != nil {
		t.Errorf("unexpected item error: %v", batch[0].Error)
	}
}

func TestBatchCallItemErrors(t *testing.T) {
	body := batchResponseBody(`[{"jsonrpc":"2.0","id":1,"result":42},{"jsonrpc":"2.0","id":2,"error":{"code":-32601,"message":"missing"}}]`)
	c, err := DialWithClient("http://example.test", &http.Client{Transport: body})
	if err != nil {
		t.Fatal(err)
	}
	var value int
	batch := []BatchElem{{Method: "test", Result: &value}, {Method: "unknown", Result: new(int)}}
	if err := c.BatchCall(batch); err != nil {
		t.Fatal(err)
	}
	if value != 42 || batch[0].Error != nil || batch[1].Error == nil || batch[1].Error.Error() != "missing" {
		t.Fatalf("got value %d and item errors %v, %v", value, batch[0].Error, batch[1].Error)
	}
}
