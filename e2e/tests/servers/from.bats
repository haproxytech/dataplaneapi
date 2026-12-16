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
load "../../libs/get_json_path"
load '../../libs/haproxy_config_setup'
load '../../libs/haproxy_version'
load '../../libs/haproxy_worker'
load '../../libs/resource_client'
load '../../libs/version'

load '../runtime_apply/utils/_helpers'
load 'utils/_helpers'

@test "servers: Add and replace a server with from" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"
  local pid; pid=$(haproxy_worker_pid)

  # adding is applied at runtime, replacing the from of a server needs a reload
  resource_post "$_BACKEND_BASE_PATH/test_backend/servers" "data/from.json" "force_reload=true"
  assert_equal "$SC" 201
  assert_equal "$(haproxy_worker_pid)" "$pid"

  resource_get "$_BACKEND_BASE_PATH/test_backend/servers/server_from"
  assert_equal "$SC" 200
  assert_equal "srv:test_backend/server_01" "$(get_json_path "$BODY" '.from')"

  resource_put "$_BACKEND_BASE_PATH/test_backend/servers/server_02" "data/from_replace.json" "force_reload=true"
  assert_equal "$SC" 200
  wait_new_worker "$pid"

  resource_get "$_BACKEND_BASE_PATH/test_backend/servers/server_02"
  assert_equal "be:test_backend" "$(get_json_path "$BODY" '.from')"
}

@test "servers: Reject from in a peers section" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_post "$_PEER_BASE_PATH/fusion/servers" "data/from.json" "force_reload=true"
  assert_equal "$SC" 400
}

@test "servers: Reject a malformed from" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  # the error message quotes the pattern, which resource_post cannot parse
  get_version
  run dpa_curl POST "$_BACKEND_BASE_PATH/test_backend/servers?version=${VERSION}&force_reload=true" "data/from_malformed.json"
  assert_success
  assert_output --partial "from in body should match"
  assert_equal "$(tail -n 1 <<< "$output")" "422"
}
