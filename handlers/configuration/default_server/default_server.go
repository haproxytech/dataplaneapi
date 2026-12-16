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

package default_server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	client_native "github.com/haproxytech/client-native/v35"

	cn "github.com/haproxytech/dataplaneapi/client-native"
	"github.com/haproxytech/dataplaneapi/handlers/middleware"
	"github.com/haproxytech/dataplaneapi/handlers/respond"
	"github.com/haproxytech/dataplaneapi/reload_agent"
)

// RegisterRouter registers the default server routes with spec-based request validation.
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

// HandlerImpl implements ServerInterface for HAProxy named default server configuration.
type HandlerImpl struct {
	Client      client_native.HAProxyClient
	ReloadAgent reload_agent.IReloadAgent
}

// --- Backend ---

func (h *HandlerImpl) GetAllDefaultServerBackend(w http.ResponseWriter, r *http.Request, parentName string, params GetAllDefaultServerBackendParams) {
	h.getAllDefaultServer(w, r, "backend", parentName, params.TransactionId)
}

func (h *HandlerImpl) CreateDefaultServerBackend(w http.ResponseWriter, r *http.Request, parentName string, params CreateDefaultServerBackendParams) {
	h.createDefaultServer(w, r, "backend", parentName, params.TransactionId, int64(params.Version), params.ForceReload)
}

func (h *HandlerImpl) DeleteDefaultServerBackend(w http.ResponseWriter, r *http.Request, parentName string, name string, params DeleteDefaultServerBackendParams) {
	h.deleteDefaultServer(w, r, "backend", parentName, name, params.TransactionId, int64(params.Version), params.ForceReload)
}

func (h *HandlerImpl) GetDefaultServerBackend(w http.ResponseWriter, r *http.Request, parentName string, name string, params GetDefaultServerBackendParams) {
	h.getDefaultServer(w, r, "backend", parentName, name, params.TransactionId)
}

func (h *HandlerImpl) ReplaceDefaultServerBackend(w http.ResponseWriter, r *http.Request, parentName string, name string, params ReplaceDefaultServerBackendParams) {
	h.replaceDefaultServer(w, r, "backend", parentName, name, params.TransactionId, int64(params.Version), params.ForceReload)
}

// --- Defaults ---

func (h *HandlerImpl) GetAllDefaultServerDefaults(w http.ResponseWriter, r *http.Request, parentName string, params GetAllDefaultServerDefaultsParams) {
	h.getAllDefaultServer(w, r, "defaults", parentName, params.TransactionId)
}

func (h *HandlerImpl) CreateDefaultServerDefaults(w http.ResponseWriter, r *http.Request, parentName string, params CreateDefaultServerDefaultsParams) {
	h.createDefaultServer(w, r, "defaults", parentName, params.TransactionId, int64(params.Version), params.ForceReload)
}

func (h *HandlerImpl) DeleteDefaultServerDefaults(w http.ResponseWriter, r *http.Request, parentName string, name string, params DeleteDefaultServerDefaultsParams) {
	h.deleteDefaultServer(w, r, "defaults", parentName, name, params.TransactionId, int64(params.Version), params.ForceReload)
}

func (h *HandlerImpl) GetDefaultServerDefaults(w http.ResponseWriter, r *http.Request, parentName string, name string, params GetDefaultServerDefaultsParams) {
	h.getDefaultServer(w, r, "defaults", parentName, name, params.TransactionId)
}

func (h *HandlerImpl) ReplaceDefaultServerDefaults(w http.ResponseWriter, r *http.Request, parentName string, name string, params ReplaceDefaultServerDefaultsParams) {
	h.replaceDefaultServer(w, r, "defaults", parentName, name, params.TransactionId, int64(params.Version), params.ForceReload)
}

// --- Shared implementations ---

func (h *HandlerImpl) getAllDefaultServer(w http.ResponseWriter, r *http.Request, parentType, parentName, txID string) {
	cfg, err := h.Client.Configuration()
	if err != nil {
		respond.Error(w, err)
		return
	}
	_, defaultServers, err := cfg.GetDefaultServers(parentType, parentName, txID)
	if err != nil {
		respond.Error(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, defaultServers)
}

func (h *HandlerImpl) getDefaultServer(w http.ResponseWriter, r *http.Request, parentType, parentName, name, txID string) {
	cfg, err := h.Client.Configuration()
	if err != nil {
		respond.Error(w, err)
		return
	}
	_, defaultServer, err := cfg.GetDefaultServer(name, parentType, parentName, txID)
	if err != nil {
		respond.Error(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, defaultServer)
}

func (h *HandlerImpl) createDefaultServer(w http.ResponseWriter, r *http.Request, parentType, parentName, txID string, version int64, forceReload bool) {
	if txID != "" && forceReload {
		respond.BadRequest(w, "Both force_reload and transaction specified, specify only one")
		return
	}
	var data DefaultServer
	if !respond.DecodeBody(r, w, &data) {
		return
	}
	cfg, err := h.Client.Configuration()
	if err != nil {
		respond.Error(w, err)
		return
	}
	if err = cfg.CreateDefaultServer(parentType, parentName, &data, txID, version); err != nil {
		respond.Error(w, err)
		return
	}
	if txID == "" {
		respond.Committed(w, h.ReloadAgent, cn.NeedsReload(version), forceReload, http.StatusCreated, &data)
		return
	}
	respond.JSON(w, http.StatusAccepted, &data)
}

func (h *HandlerImpl) deleteDefaultServer(w http.ResponseWriter, r *http.Request, parentType, parentName, name, txID string, version int64, forceReload bool) {
	if txID != "" && forceReload {
		respond.BadRequest(w, "Both force_reload and transaction specified, specify only one")
		return
	}
	cfg, err := h.Client.Configuration()
	if err != nil {
		respond.Error(w, err)
		return
	}
	if err = cfg.DeleteDefaultServer(name, parentType, parentName, txID, version); err != nil {
		respond.Error(w, err)
		return
	}
	if txID == "" {
		respond.Committed(w, h.ReloadAgent, cn.NeedsReload(version), forceReload, http.StatusNoContent, nil)
		return
	}
	respond.Accepted(w, "", nil)
}

func (h *HandlerImpl) replaceDefaultServer(w http.ResponseWriter, r *http.Request, parentType, parentName, name, txID string, version int64, forceReload bool) {
	if txID != "" && forceReload {
		respond.BadRequest(w, "Both force_reload and transaction specified, specify only one")
		return
	}
	var data DefaultServer
	if !respond.DecodeBody(r, w, &data) {
		return
	}
	cfg, err := h.Client.Configuration()
	if err != nil {
		respond.Error(w, err)
		return
	}
	if err = cfg.EditDefaultServer(name, parentType, parentName, &data, txID, version); err != nil {
		respond.Error(w, err)
		return
	}
	if txID == "" {
		respond.Committed(w, h.ReloadAgent, cn.NeedsReload(version), forceReload, http.StatusOK, &data)
		return
	}
	respond.JSON(w, http.StatusAccepted, &data)
}
