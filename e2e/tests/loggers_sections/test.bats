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
load '../../libs/get_json_path'
load '../../libs/haproxy_config_setup'
load '../../libs/haproxy_version'
load '../../libs/resource_client'
load '../../libs/version'

load 'utils/_helpers'

@test "loggers_sections: Return all loggers sections" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_get "$_LOGGERS_BASE_PATH"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ". | length")" 2
  assert_equal "$(get_json_path "$BODY" ".[0].name")" "applogs"
  assert_equal "$(get_json_path "$BODY" ".[1].name")" "audit"
  assert_equal "$(get_json_path "$BODY" ".[0].log_target_list")" "null"

  resource_get "$_LOGGERS_BASE_PATH" "full_section=true"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ".[0].log_target_list | length")" 2
  assert_equal "$(get_json_path "$BODY" ".[1].log_target_list[0].address")" "127.0.0.1:516"
}

@test "loggers_sections: Return one loggers section" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_get "$_LOGGERS_BASE_PATH/applogs"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ".name")" "applogs"

  resource_get "$_LOGGERS_BASE_PATH/applogs" "full_section=true"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ".log_target_list | length")" 2
  assert_equal "$(get_json_path "$BODY" ".log_target_list[1].facility")" "local1"
  assert_equal "$(get_json_path "$BODY" ".log_target_list[1].level")" "notice"

  resource_get "$_LOGGERS_BASE_PATH/missing"
  assert_equal "$SC" 404
}

@test "loggers_sections: Create a loggers section" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_post "$_LOGGERS_BASE_PATH" "data/post.json" "force_reload=true"
  assert_equal "$SC" 201
  assert_equal "$(get_json_path "$BODY" ".name")" "created"

  resource_get "$_LOGGERS_BASE_PATH/created"
  assert_equal "$SC" 200

  resource_post "$_LOGGERS_BASE_PATH" "data/post.json" "force_reload=true"
  assert_equal "$SC" 409

  resource_post "$_LOGGERS_BASE_PATH" "data/post_invalid.json" "force_reload=true"
  assert_equal "$SC" 422
}

@test "loggers_sections: Create a loggers section with its log targets" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_post "$_LOGGERS_BASE_PATH" "data/post_full.json" "force_reload=true&full_section=true"
  assert_equal "$SC" 201

  resource_get "$_LOGGERS_BASE_PATH/full" "full_section=true"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ".log_target_list | length")" 1
  assert_equal "$(get_json_path "$BODY" ".log_target_list[0].address")" "127.0.0.1:517"
}

@test "loggers_sections: Replace a loggers section" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_put "$_LOGGERS_BASE_PATH/applogs" "data/put.json" "force_reload=true&full_section=true"
  assert_equal "$SC" 200

  resource_get "$_LOGGERS_BASE_PATH/applogs" "full_section=true"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ".log_target_list | length")" 1
  assert_equal "$(get_json_path "$BODY" ".log_target_list[0].address")" "127.0.0.1:600"

  resource_put "$_LOGGERS_BASE_PATH/applogs" "data/put_wrong_name.json" "force_reload=true"
  assert_equal "$SC" 400

  resource_put "$_LOGGERS_BASE_PATH/missing" "data/put_missing.json" "force_reload=true"
  assert_equal "$SC" 404
}

@test "loggers_sections: Delete a loggers section" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_delete "$_LOGGERS_BASE_PATH/audit" "force_reload=true"
  assert_equal "$SC" 204

  resource_get "$_LOGGERS_BASE_PATH/audit"
  assert_equal "$SC" 404

  resource_delete "$_LOGGERS_BASE_PATH/audit" "force_reload=true"
  assert_equal "$SC" 404
}

@test "loggers_sections: Manage the log targets of a loggers section" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_get "$_LOGGERS_BASE_PATH/applogs/log_targets"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ". | length")" 2

  resource_post "$_LOGGERS_BASE_PATH/applogs/log_targets/0" "data/log_target.json" "force_reload=true"
  assert_equal "$SC" 201

  resource_get "$_LOGGERS_BASE_PATH/applogs/log_targets/0"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ".address")" "127.0.0.1:700"

  resource_put "$_LOGGERS_BASE_PATH/applogs/log_targets/1" "data/log_target.json" "force_reload=true"
  assert_equal "$SC" 200

  resource_delete "$_LOGGERS_BASE_PATH/applogs/log_targets/2" "force_reload=true"
  assert_equal "$SC" 204

  resource_get "$_LOGGERS_BASE_PATH/applogs/log_targets"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ". | length")" 2
  assert_equal "$(get_json_path "$BODY" ".[1].address")" "127.0.0.1:700"

  resource_put "$_LOGGERS_BASE_PATH/applogs/log_targets" "data/log_targets.json" "force_reload=true"
  assert_equal "$SC" 200

  resource_get "$_LOGGERS_BASE_PATH/applogs/log_targets"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ". | length")" 3
  assert_equal "$(get_json_path "$BODY" ".[2].address")" "127.0.0.1:703"

  resource_post "$_LOGGERS_BASE_PATH/ghost/log_targets/0" "data/log_target.json" "force_reload=true"
  assert_equal "$SC" 400
}

@test "loggers_sections: Log to loggers sections from a frontend" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_post "$_FRONTEND_BASE_PATH/test_frontend/log_targets/0" "data/log_to.json" "force_reload=true"
  assert_equal "$SC" 201

  resource_get "$_FRONTEND_BASE_PATH/test_frontend/log_targets/0"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ".loggers | length")" 2
  assert_equal "$(get_json_path "$BODY" ".loggers[0]")" "applogs"
  assert_equal "$(get_json_path "$BODY" ".loggers[1]")" "audit"
}

@test "loggers_sections: Add a do-log rule that logs to a loggers section" {
  haproxy_version_ge "3.5" || skip "requires HAProxy 3.5+"

  resource_post "$_FRONTEND_BASE_PATH/test_frontend/http_request_rules/0" "data/do_log.json" "force_reload=true"
  assert_equal "$SC" 201

  resource_get "$_FRONTEND_BASE_PATH/test_frontend/http_request_rules/0"
  assert_equal "$SC" 200
  assert_equal "$(get_json_path "$BODY" ".type")" "do-log"
  assert_equal "$(get_json_path "$BODY" ".loggers[0]")" "applogs"
}
