#!/usr/bin/env bats
#
# Copyright 2026 HAProxy Technologies
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http:#www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

load '../../libs/dataplaneapi'
load '../../libs/get_json_path'
load '../../libs/haproxy_config_setup'
load '../../libs/haproxy_version'
load '../../libs/resource_client'
load '../../libs/haproxy_worker'
load '../../libs/version'

load '../runtime_apply/utils/_helpers'
load 'utils/_helpers'

@test "default_servers: Add, replace and delete a default server in a backend" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"
  local pid; pid=$(haproxy_worker_pid)

  resource_post "$_BACKEND_BASE_PATH/test_backend/default_servers" "data/backend.json" "force_reload=true"
  assert_equal "$SC" 201
  wait_new_worker "$pid"

  resource_get "$_BACKEND_BASE_PATH/test_backend/default_servers/dset"
  assert_equal "$SC" 200
  assert_equal "dset" "$(get_json_path "$BODY" '.name')"
  assert_equal "enabled" "$(get_json_path "$BODY" '.check')"
  assert_equal "5" "$(get_json_path "$BODY" '.weight')"

  resource_put "$_BACKEND_BASE_PATH/test_backend/default_servers/dset" "data/replace.json" "force_reload=true"
  assert_equal "$SC" 200
  resource_get "$_BACKEND_BASE_PATH/test_backend/default_servers/dset"
  assert_equal "9" "$(get_json_path "$BODY" '.weight')"

  resource_delete "$_BACKEND_BASE_PATH/test_backend/default_servers/dset" "force_reload=true"
  assert_equal "$SC" 204
  resource_get "$_BACKEND_BASE_PATH/test_backend/default_servers/dset"
  assert_equal "$SC" 404
}

@test "default_servers: Add a default server in a defaults section" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_post "$_DEFAULTS_BASE_PATH/other_defaults/default_servers" "data/defaults.json" "force_reload=true"
  assert_equal "$SC" 201

  resource_get "$_DEFAULTS_BASE_PATH/other_defaults/default_servers/dset_defaults"
  assert_equal "$SC" 200
  assert_equal "dset_defaults" "$(get_json_path "$BODY" '.name')"
  assert_equal "7" "$(get_json_path "$BODY" '.weight')"
}

@test "default_servers: List the default servers of a section" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_post "$_BACKEND_BASE_PATH/test_backend/default_servers" "data/backend.json" "force_reload=true"
  assert_equal "$SC" 201

  resource_get "$_BACKEND_BASE_PATH/test_backend/default_servers"
  assert_equal "$SC" 200
  assert_equal "2" "$(get_json_path "$BODY" 'length')"
  assert_equal "dset" "$(get_json_path "$BODY" '.[0].name')"
  assert_equal "preexisting" "$(get_json_path "$BODY" '.[1].name')"

  resource_get "$_BACKEND_BASE_PATH/empty_backend/default_servers"
  assert_equal "$SC" 200
  assert_equal "0" "$(get_json_path "$BODY" 'length')"
}

@test "default_servers: Reject an invalid default server in a backend" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_post "$_BACKEND_BASE_PATH/test_backend/default_servers" "data/no_name.json" "force_reload=true"
  assert_equal "$SC" 400

  resource_post "$_BACKEND_BASE_PATH/test_backend/default_servers" "data/backend.json" "force_reload=true"
  assert_equal "$SC" 201
  resource_post "$_BACKEND_BASE_PATH/test_backend/default_servers" "data/backend.json" "force_reload=true"
  assert_equal "$SC" 409

  resource_put "$_BACKEND_BASE_PATH/test_backend/default_servers/dset" "data/defaults.json" "force_reload=true"
  assert_equal "$SC" 400
}
