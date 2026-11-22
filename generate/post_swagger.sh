#!/bin/bash

set -e
echo -n " ---> adding serverStartedCallback() to "
sed -i "s/wg.Wait()/serverStartedCallback()\nwg.Wait()/g" server.go
# go-swagger pins CurvePreferences to P-256, which opts out of the Go default groups
sed -i '/Only use curves which have assembly implementations/,/CurvePreferences:/c\
// CurvePreferences left nil: Go >= 1.24 defaults prefer the\
// post-quantum hybrid X25519MLKEM768 and auto-adopt new groups\
// as the toolchain updates.' server.go
go fmt server.go
