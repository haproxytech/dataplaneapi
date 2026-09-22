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

package profiling

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	client_native "github.com/haproxytech/client-native/v35"
	"github.com/haproxytech/client-native/v35/runtime"

	"github.com/haproxytech/dataplaneapi/handlers/middleware"
	"github.com/haproxytech/dataplaneapi/handlers/respond"
)

// RegisterRouter registers all profiling routes onto r using spec-based request validation.
func RegisterRouter(r chi.Router, client client_native.HAProxyClient) error {
	spec, err := GetSpec()
	if err != nil {
		return err
	}
	HandlerWithOptions(&HandlerImpl{Client: client}, ChiServerOptions{
		BaseRouter:       r,
		Middlewares:      []MiddlewareFunc{middleware.NewValidator(spec)},
		ErrorHandlerFunc: middleware.ErrorHandler,
	})
	return nil
}

// HandlerImpl implements ServerInterface for the HAProxy runtime profiling operations.
type HandlerImpl struct {
	Client client_native.HAProxyClient
}

func (h *HandlerImpl) GetProfiling(w http.ResponseWriter, r *http.Request) {
	rt, err := h.Client.Runtime()
	if err != nil {
		respond.Error(w, err)
		return
	}
	status, err := rt.ShowProfilingStatus()
	if err != nil {
		respond.RuntimeError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, status)
}

// SetProfiling applies the modes present in the body and returns the resulting status.
func (h *HandlerImpl) SetProfiling(w http.ResponseWriter, r *http.Request) {
	var data SetProfilingJSONRequestBody
	if !respond.DecodeBody(r, w, &data) {
		return
	}

	rt, err := h.Client.Runtime()
	if err != nil {
		respond.Error(w, err)
		return
	}
	if err = rt.SetProfiling(&data); err != nil {
		respond.RuntimeError(w, err)
		return
	}
	status, err := rt.ShowProfilingStatus()
	if err != nil {
		respond.RuntimeError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, status)
}

func (h *HandlerImpl) GetProfilingTasks(w http.ResponseWriter, r *http.Request, params GetProfilingTasksParams) {
	opts, ok := dumpOptions(w, string(params.Sort), params.Aggregate, params.MaxLines)
	if !ok {
		return
	}
	rt, err := h.Client.Runtime()
	if err != nil {
		respond.Error(w, err)
		return
	}
	dump, err := rt.ShowProfilingTasks(opts)
	if err != nil {
		respond.RuntimeError(w, err)
		return
	}
	writePlainText(w, dump)
}

func (h *HandlerImpl) GetProfilingMemory(w http.ResponseWriter, r *http.Request, params GetProfilingMemoryParams) {
	opts, ok := dumpOptions(w, string(params.Sort), params.Aggregate, params.MaxLines)
	if !ok {
		return
	}
	rt, err := h.Client.Runtime()
	if err != nil {
		respond.Error(w, err)
		return
	}
	dump, err := rt.ShowProfilingMemory(opts)
	if err != nil {
		respond.RuntimeError(w, err)
		return
	}
	writePlainText(w, dump)
}

// dumpOptions maps the query parameters of the dump operations onto the runtime
// client options. An unknown sort order, which the request validator normally
// rejects first, is answered with 400 and reported as not ok.
func dumpOptions(w http.ResponseWriter, order string, aggregate bool, maxLines int) (runtime.ProfilingDumpOptions, bool) {
	opts := runtime.ProfilingDumpOptions{Aggregate: aggregate, MaxLines: maxLines}
	switch order {
	case "", "usage":
		opts.Sort = runtime.ProfilingSortUsage
	case "address":
		opts.Sort = runtime.ProfilingSortAddress
	case "time":
		opts.Sort = runtime.ProfilingSortTime
	case "context":
		opts.Sort = runtime.ProfilingSortContext
	default:
		respond.BadRequest(w, "unknown sort order: "+order)
		return opts, false
	}
	return opts, true
}

// writePlainText writes a runtime dump as a text/plain body.
func writePlainText(w http.ResponseWriter, data string) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	respond.Write(w, []byte(data))
}
