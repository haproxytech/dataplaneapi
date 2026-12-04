#!/usr/bin/env bash
#
# Copyright 2021 HAProxy Technologies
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

_STORAGE_SSL_CERTS_BASE_PATH="/services/haproxy/storage/ssl_certificates"

# haproxy_reload_count counts the reloads the HAProxy master logged. Lines a
# finishing reload prints later, such as "Former worker exited", are not reloads.
function haproxy_reload_count() {
  docker logs "${DOCKER_CONTAINER_NAME}" 2>&1 | grep -c -e "Reloading HAProxy" -e "Reexecuting Master process"
}
