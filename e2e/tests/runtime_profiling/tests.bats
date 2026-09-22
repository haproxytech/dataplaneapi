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
#

load '../../libs/dataplaneapi'
load '../../libs/resource_client'
load '../../libs/version'
load '../../libs/haproxy_version'

_PROFILING_PATH="/services/haproxy/runtime/profiling"

@test "runtime_profiling: Return the profiling status" {
    resource_get "$_PROFILING_PATH"
    assert_equal "$SC" 200
    tasks="$(jq -r .tasks <<< "$BODY")"
    memory="$(jq -r .memory <<< "$BODY")"
    [[ "$tasks" =~ ^(on|off|auto)$ ]]
    [[ "$memory" =~ ^(on|off)$ ]]
}

@test "runtime_profiling: Enable per-task profiling" {
    run dpa_curl PUT "$_PROFILING_PATH" "data/tasks_on.json"
    assert_success
    dpa_curl_status_body '$output'
    assert_equal "$SC" 200
    assert_equal "$(jq -r .tasks <<< "$BODY")" "on"
    assert_equal "$(jq -r .tasks_active <<< "$BODY")" "true"
}

@test "runtime_profiling: Set per-task profiling to auto" {
    run dpa_curl PUT "$_PROFILING_PATH" "data/tasks_auto.json"
    assert_success
    dpa_curl_status_body '$output'
    assert_equal "$SC" 200
    assert_equal "$(jq -r .tasks <<< "$BODY")" "auto"
}

@test "runtime_profiling: Dump per-task profiling" {
    run dpa_curl GET "$_PROFILING_PATH/tasks?sort=address"
    assert_success
    dpa_curl_status_body_safe '$output'
    assert_equal "$SC" 200
}

@test "runtime_profiling: Dump memory profiling" {
    run dpa_curl GET "$_PROFILING_PATH/memory"
    assert_success
    dpa_curl_status_body_safe '$output'
    assert_equal "$SC" 200
}

@test "runtime_profiling: Reject an invalid mode" {
    # the body schema is bound to the client-native model, so the enum is
    # checked by the model validation, which answers 422
    run dpa_curl PUT "$_PROFILING_PATH" "data/tasks_bogus.json"
    assert_success
    dpa_curl_status_body '$output'
    assert_equal "$SC" 422
}
