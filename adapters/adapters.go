// Copyright 2019 HAProxy Technologies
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

package adapters

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"

	"github.com/go-openapi/runtime/server-middleware/docui"
	clientnative "github.com/haproxytech/client-native/v35"
	cn_configuration "github.com/haproxytech/client-native/v35/configuration"
	"github.com/haproxytech/client-native/v35/models"
	dapi_configuration "github.com/haproxytech/dataplaneapi/configuration"
	"github.com/haproxytech/dataplaneapi/log"
)

// Adapter is just a wrapper over http handler function
type Adapter func(http.Handler) http.Handler

type frame struct {
	File string
	Name string
	Line int
}

type stack []frame

func (f frame) String() string {
	return fmt.Sprintf("%s:%d %s", f.File, f.Line, f.Name)
}

func (s stack) String() string {
	str := ""
	for _, f := range s {
		str = fmt.Sprintf("%v\n%v", str, f.String())
	}
	return str
}

func callers() stack {
	pcs := make([]uintptr, 32)
	num := runtime.Callers(5, pcs)
	st := make(stack, num)
	for i, pc := range pcs[:num] {
		fun := runtime.FuncForPC(pc)
		file, line := fun.FileLine(pc - 1)
		st[i].File = file
		st[i].Line = line
		st[i].Name = stripPackage(fun.Name())
	}
	return st
}

func stripPackage(n string) string {
	slashI := strings.LastIndex(n, "/")
	if slashI == -1 {
		slashI = 0
	}
	dotI := strings.Index(n[slashI:], ".")
	if dotI == -1 {
		return n
	}
	return n[slashI+dotI+1:]
}

// RecoverMiddleware used for recovering from panic, logs the panic to given logger and returns 500
func RecoverMiddleware(logger *log.Logger) func(h http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					frames := callers()

					fields := make(map[string]any)
					fields["stack_trace"] = frames.String()
					logger.WithFieldsf(fields, log.ErrorLevel, "Panic %v", err)

					w.WriteHeader(http.StatusInternalServerError)

					code := int64(http.StatusInternalServerError)
					msg := fmt.Sprintf("%v: %v", err, frames[0].String())
					e := &models.Error{
						Code:    &code,
						Message: &msg,
					}

					errMsg, _ := e.MarshalJSON()
					ct := r.Header.Get("Content-Type")
					if strings.HasPrefix(ct, "application/json") {
						w.Header().Set("Content-Type", "application/json")
					}
					w.Write(errMsg)
				}
			}()
			h.ServeHTTP(w, r)
		}
		return http.HandlerFunc(fn)
	}
}

func ApacheLogMiddleware(logger *log.ACLLogger) Adapter {
	return func(h http.Handler) http.Handler {
		apacheLogWritter := logger.Writer()
		return logger.ApacheLog.Wrap(h, apacheLogWritter)
	}
}

type serverWriter struct {
	w             http.ResponseWriter
	client        cn_configuration.Configuration
	transactionID string
	wroteHeader   bool
}

func (s serverWriter) WriteHeader(code int) {
	if !s.wroteHeader {
		version, err := fetchConfgVersion(s.client, s.transactionID)
		if err == nil {
			s.w.Header().Set("Configuration-Version", version)
		}
		s.wroteHeader = true //nolint:staticcheck
	}
	s.w.WriteHeader(code)
}

func (s serverWriter) Write(b []byte) (int, error) {
	return s.w.Write(b)
}

func (s serverWriter) Header() http.Header {
	return s.w.Header()
}

func ConfigVersionMiddleware(client clientnative.HAProxyClient) Adapter {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			qs := r.URL.Query()
			tID := qs.Get("transaction_id")
			configuration, err := client.Configuration()
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotImplemented)
				return
			}
			sw := serverWriter{
				w:             w,
				client:        configuration,
				transactionID: tID,
				wroteHeader:   false,
			}
			h.ServeHTTP(sw, r)
		})
	}
}

func fetchConfgVersion(client cn_configuration.Configuration, transactionID string) (string, error) {
	var v int64
	var err error
	if transactionID == "" {
		v, err = client.GetConfigurationVersion("")
	} else {
		tr, _ := client.GetTransaction(transactionID)
		if tr != nil && tr.Status == models.TransactionStatusInProgress {
			v, err = client.GetConfigurationVersion(tr.ID)
		}
	}
	if err == nil {
		return strconv.FormatInt(v, 10), nil
	}
	return "", err
}

// BasicAuthMiddleware enforces HTTP Basic authentication on every request,
// except requests that arrived over TLS with a client certificate verified
// against the configured CA (mTLS). The HTTP and Unix listeners share this
// handler and never set r.TLS, so they always require credentials.
func BasicAuthMiddleware() Adapter {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.TLS != nil && len(r.TLS.VerifiedChains) > 0 {
				h.ServeHTTP(w, r)
				return
			}
			user, pass, ok := r.BasicAuth()
			if !ok {
				writeUnauthorized(w, "missing or invalid authorization")
				return
			}
			if _, err := dapi_configuration.AuthenticateUser(user, pass); err != nil {
				writeUnauthorized(w, err.Error())
				return
			}
			h.ServeHTTP(w, r)
		})
	}
}

// CrossOriginProtectionMiddleware rejects cross-origin non-safe requests from
// browsers (CSRF): basic-auth credentials cached by a browser are sent on
// cross-site form posts. Non-browser clients send no Sec-Fetch-Site/Origin and
// are not affected.
func CrossOriginProtectionMiddleware() Adapter {
	return http.NewCrossOriginProtection().Handler
}

// MaxBodySizeMiddleware caps every request body at maxSize bytes with
// http.MaxBytesReader. The spec validator buffers the full body in memory
// before handlers run, so without a cap a single oversized upload can exhaust
// the process. A maxSize of 0 disables the limit.
func MaxBodySizeMiddleware(maxSize int64) Adapter {
	return func(h http.Handler) http.Handler {
		if maxSize <= 0 {
			return h
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, maxSize)
			}
			h.ServeHTTP(w, r)
		})
	}
}

// SpecDocsMiddleware serves the raw OpenAPI v2 document at /swagger.json and a Redoc
// documentation UI at {basePath}/docs, both without authentication, matching the
// behavior of the previous go-swagger server. All other requests pass through.
func SpecDocsMiddleware(swaggerJSON []byte, basePath, title string) Adapter {
	return func(h http.Handler) http.Handler {
		return docui.ServeSpec(swaggerJSON,
			docui.Redoc(h, docui.WithUIBasePath(basePath), docui.WithUITitle(title)))
	}
}

func writeUnauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("WWW-Authenticate", `Basic realm="API"`)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	code := int64(http.StatusUnauthorized)
	e := &models.Error{Code: &code, Message: &msg}
	b, _ := e.MarshalJSON()
	_, _ = w.Write(b)
}
