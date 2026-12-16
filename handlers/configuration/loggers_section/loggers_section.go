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

package loggers_section

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	client_native "github.com/haproxytech/client-native/v35"

	cn "github.com/haproxytech/dataplaneapi/client-native"
	"github.com/haproxytech/dataplaneapi/handlers/middleware"
	"github.com/haproxytech/dataplaneapi/handlers/respond"
	"github.com/haproxytech/dataplaneapi/reload_agent"
)

// RegisterRouter registers all loggers_section routes onto r using spec-based request validation
// and a shared error handler.
func RegisterRouter(r chi.Router, client client_native.HAProxyClient, ra reload_agent.IReloadAgent) error {
	spec, err := GetSpec()
	if err != nil {
		return err
	}
	HandlerWithOptions(&HandlerImpl{Client: client, ReloadAgent: ra}, ChiServerOptions{
		BaseRouter:       r,
		Middlewares:      []MiddlewareFunc{middleware.NewValidator(spec)},
		ErrorHandlerFunc: middleware.ErrorHandler,
	})
	return nil
}

// HandlerImpl implements ServerInterface for HAProxy loggers_section configuration.
type HandlerImpl struct {
	Client      client_native.HAProxyClient
	ReloadAgent reload_agent.IReloadAgent
}

func (h *HandlerImpl) GetLoggersSections(w http.ResponseWriter, r *http.Request, params GetLoggersSectionsParams) {
	cfg, err := h.Client.Configuration()
	if err != nil {
		respond.Error(w, err)
		return
	}
	var loggersSections LoggersSections
	if params.FullSection {
		_, loggersSections, err = cfg.GetStructuredLoggersSections(params.TransactionId)
	} else {
		_, loggersSections, err = cfg.GetLoggersSections(params.TransactionId)
	}
	if err != nil {
		respond.Error(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, loggersSections)
}

func (h *HandlerImpl) CreateLoggersSection(w http.ResponseWriter, r *http.Request, params CreateLoggersSectionParams) {
	if params.TransactionId != "" && params.ForceReload {
		respond.BadRequest(w, "Both force_reload and transaction specified, specify only one")
		return
	}
	var data LoggersSection
	if !respond.DecodeBody(r, w, &data) {
		return
	}
	cfg, err := h.Client.Configuration()
	if err != nil {
		respond.Error(w, err)
		return
	}
	if params.FullSection {
		err = cfg.CreateStructuredLoggersSection(&data, params.TransactionId, int64(params.Version))
	} else {
		err = cfg.CreateLoggersSection(&data, params.TransactionId, int64(params.Version))
	}
	if err != nil {
		respond.Error(w, err)
		return
	}
	if params.TransactionId == "" {
		respond.Committed(w, h.ReloadAgent, cn.NeedsReload(int64(params.Version)), params.ForceReload, http.StatusCreated, &data)
		return
	}
	respond.JSON(w, http.StatusAccepted, &data)
}

func (h *HandlerImpl) DeleteLoggersSection(w http.ResponseWriter, r *http.Request, name string, params DeleteLoggersSectionParams) {
	if params.TransactionId != "" && params.ForceReload {
		respond.BadRequest(w, "Both force_reload and transaction specified, specify only one")
		return
	}
	cfg, err := h.Client.Configuration()
	if err != nil {
		respond.Error(w, err)
		return
	}
	if err = cfg.DeleteLoggersSection(name, params.TransactionId, int64(params.Version)); err != nil {
		respond.Error(w, err)
		return
	}
	if params.TransactionId == "" {
		respond.Committed(w, h.ReloadAgent, cn.NeedsReload(int64(params.Version)), params.ForceReload, http.StatusNoContent, nil)
		return
	}
	respond.Accepted(w, "", nil)
}

func (h *HandlerImpl) GetLoggersSection(w http.ResponseWriter, r *http.Request, name string, params GetLoggersSectionParams) {
	cfg, err := h.Client.Configuration()
	if err != nil {
		respond.Error(w, err)
		return
	}
	var loggersSection *LoggersSection
	if params.FullSection {
		_, loggersSection, err = cfg.GetStructuredLoggersSection(name, params.TransactionId)
	} else {
		_, loggersSection, err = cfg.GetLoggersSection(name, params.TransactionId)
	}
	if err != nil {
		respond.Error(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, loggersSection)
}

func (h *HandlerImpl) ReplaceLoggersSection(w http.ResponseWriter, r *http.Request, name string, params ReplaceLoggersSectionParams) {
	if params.TransactionId != "" && params.ForceReload {
		respond.BadRequest(w, "Both force_reload and transaction specified, specify only one")
		return
	}
	var data LoggersSection
	if !respond.DecodeBody(r, w, &data) {
		return
	}
	cfg, err := h.Client.Configuration()
	if err != nil {
		respond.Error(w, err)
		return
	}
	if params.FullSection {
		err = cfg.EditStructuredLoggersSection(name, &data, params.TransactionId, int64(params.Version))
	} else {
		err = cfg.EditLoggersSection(name, &data, params.TransactionId, int64(params.Version))
	}
	if err != nil {
		respond.Error(w, err)
		return
	}
	if params.TransactionId == "" {
		respond.Committed(w, h.ReloadAgent, cn.NeedsReload(int64(params.Version)), params.ForceReload, http.StatusOK, &data)
		return
	}
	respond.JSON(w, http.StatusAccepted, &data)
}
