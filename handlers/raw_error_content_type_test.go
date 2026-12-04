// Copyright 2026 HAProxy Technologies
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"
	"github.com/haproxytech/client-native/v6/models"
	"github.com/haproxytech/dataplaneapi/operations/configuration"
)

// The handlers pass the error model already serialized as JSON text.
// The runtime negotiates text/plain for the raw configuration operations and
// sets that Content-Type before the responder writes.
func writeAsTextPlain(r middleware.Responder) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	rec.Header().Set(runtime.HeaderContentType, runtime.TextMime)
	jsonErrorResponder{r}.WriteResponse(rec, runtime.TextProducer())
	return rec
}

func writeAsJSON(r middleware.Responder) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	rec.Header().Set(runtime.HeaderContentType, runtime.JSONMime)
	jsonErrorResponder{r}.WriteResponse(rec, runtime.JSONProducer())
	return rec
}

func TestJSONErrorResponderLabelsErrorsAsJSON(t *testing.T) {
	code := int64(http.StatusBadRequest)
	msg := "invalid configuration"
	e, err := json.Marshal(&models.Error{Code: &code, Message: &msg})
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]middleware.Responder{
		"post bad request": configuration.NewPostHAProxyConfigurationBadRequest().WithPayload(string(e)),
		"post default":     configuration.NewPostHAProxyConfigurationDefault(http.StatusInternalServerError).WithPayload(string(e)),
		"get default":      configuration.NewGetHAProxyConfigurationDefault(http.StatusNotFound).WithPayload(string(e)),
	}
	for name, responder := range tests {
		for accept, write := range map[string]func(middleware.Responder) *httptest.ResponseRecorder{
			runtime.TextMime: writeAsTextPlain,
			runtime.JSONMime: writeAsJSON,
		} {
			t.Run(name+" accept "+accept, func(t *testing.T) {
				rec := write(responder)
				if got := rec.Header().Get(runtime.HeaderContentType); got != runtime.JSONMime {
					t.Fatalf("Content-Type = %q, want %q", got, runtime.JSONMime)
				}
				var body models.Error
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("body %q is not the JSON error model: %v", rec.Body.String(), err)
				}
				if body.Message == nil || *body.Message != msg {
					t.Fatalf("message = %v, want %q", body.Message, msg)
				}
			})
		}
	}
}

func TestJSONErrorResponderKeepsSuccessAsText(t *testing.T) {
	rec := writeAsTextPlain(configuration.NewPostHAProxyConfigurationCreated().WithPayload("global\n"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if got := rec.Header().Get(runtime.HeaderContentType); got != runtime.TextMime {
		t.Fatalf("Content-Type = %q, want %q", got, runtime.TextMime)
	}
	if rec.Body.String() != "global\n" {
		t.Fatalf("body = %q, want the configuration", rec.Body.String())
	}
}
