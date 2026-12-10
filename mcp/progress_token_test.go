package mcp_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestProgressTokenJSONRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		wire string
		want any
	}{
		{name: "string", wire: `"9007199254740993"`, want: "9007199254740993"},
		{name: "small integer", wire: "42", want: float64(42)},
		{name: "large integer", wire: "9007199254740993", want: json.Number("9007199254740993")},
		{name: "large negative integer", wire: "-9007199254740993", want: json.Number("-9007199254740993")},
		{name: "above int64", wire: "9223372036854775808", want: json.Number("9223372036854775808")},
		{name: "exponent", wire: "9.007199254740993e15", want: json.Number("9.007199254740993e15")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkToken := func(t *testing.T, token mcp.ProgressToken) {
				t.Helper()
				encoded, err := json.Marshal(token)
				require.NoError(t, err)
				require.Equal(t, tt.wire, string(encoded))
				require.Equal(t, tt.want, token)
			}

			t.Run("request metadata", func(t *testing.T) {
				var request mcp.CallToolRequest
				require.NoError(t, json.Unmarshal([]byte(`{"method":"tools/call","params":{"name":"work","_meta":{"progressToken":`+tt.wire+`,"custom":3}}}`), &request))
				require.NotNil(t, request.Params.Meta)
				require.Equal(t, float64(3), request.Params.Meta.AdditionalFields["custom"])
				checkToken(t, request.Params.Meta.ProgressToken)
			})

			wire := []byte(`{"jsonrpc":"2.0","method":"notifications/progress","params":{"progressToken":` + tt.wire + `,"progress":1.5,"total":2.5}}`)
			t.Run("generic client notification", func(t *testing.T) {
				var notification mcp.JSONRPCNotification
				require.NoError(t, json.Unmarshal(wire, &notification))
				require.Equal(t, 1.5, notification.Params.AdditionalFields["progress"])
				require.Equal(t, 2.5, notification.Params.AdditionalFields["total"])
				checkToken(t, notification.Params.AdditionalFields["progressToken"])
			})

			t.Run("typed progress notification", func(t *testing.T) {
				var notification mcp.ProgressNotification
				require.NoError(t, json.Unmarshal(wire, &notification))
				require.Equal(t, 1.5, notification.Params.Progress)
				require.Equal(t, 2.5, notification.Params.Total)
				checkToken(t, notification.Params.ProgressToken)
			})
		})
	}
}
