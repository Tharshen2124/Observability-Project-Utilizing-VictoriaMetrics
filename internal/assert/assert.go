package assert

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func Status(expected int, received int, t testing.TB) {
	t.Helper()
	if received != expected {
		t.Errorf("status = %d, expected %d", received, expected)
	}
}

func JSONResponse[T any](expected T, body *bytes.Buffer, t testing.TB) {
	t.Helper()
	var received T
	if err := json.Unmarshal(body.Bytes(), &received); err != nil {
		t.Fatalf("decode response %q: %v", body.String(), err)
	}
	if !reflect.DeepEqual(expected, received) {
		t.Errorf("response = %+v, expected %+v", received, expected)
	}
}
