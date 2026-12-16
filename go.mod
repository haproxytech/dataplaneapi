module github.com/haproxytech/dataplaneapi

go 1.27

require (
	github.com/GehirnInc/crypt v0.0.0-20230320061759-8cc1b52080c5
	github.com/KimMachineGun/automemlimit v1.0.2
	github.com/Masterminds/semver/v3 v3.5.0
	github.com/aws/aws-sdk-go-v2 v1.51.0
	github.com/aws/aws-sdk-go-v2/config v1.34.1
	github.com/aws/aws-sdk-go-v2/credentials v1.22.1
	github.com/aws/aws-sdk-go-v2/service/autoscaling v1.84.1
	github.com/aws/aws-sdk-go-v2/service/ec2 v1.355.1
	github.com/docker/go-units v0.5.0
	github.com/dustinkirkland/golang-petname v0.0.0-20261016130456-fdd95a3d0543
	github.com/fsnotify/fsnotify v1.10.1
	github.com/getkin/kin-openapi v0.154.0
	github.com/go-chi/chi/v5 v5.5.0
	github.com/go-openapi/errors v0.22.9
	github.com/go-openapi/runtime v0.34.1
	github.com/go-openapi/runtime/server-middleware v0.34.1
	github.com/go-openapi/strfmt v0.28.1
	github.com/go-openapi/swag/cmdutils v0.30.1
	github.com/go-openapi/swag/netutils v0.30.1
	github.com/google/go-cmp v0.7.0
	github.com/google/renameio v1.0.1
	github.com/google/uuid v1.6.0
	github.com/haproxytech/client-native/v6 v6.4.1-0.20261215102259-17eb1e719665
	github.com/jessevdk/go-flags v1.6.1
	github.com/joho/godotenv v1.5.1
	github.com/json-iterator/go v1.1.12
	github.com/kr/pretty v0.3.1
	github.com/lestrrat-go/apache-logformat v0.0.0-20210106032603-24d066f940f8
	github.com/libdns/azure v0.6.0
	github.com/libdns/cloudflare v0.2.2
	github.com/libdns/cloudns v1.2.0
	github.com/libdns/desec v1.1.1
	github.com/libdns/digitalocean v0.0.0-20250606071607-dfa7af5c2e31
	github.com/libdns/gandi v1.2.1
	github.com/libdns/godaddy v1.1.0
	github.com/libdns/googleclouddns v1.2.0
	github.com/libdns/hetzner/v2 v2.0.1
	github.com/libdns/infomaniak v0.3.0
	github.com/libdns/inwx v0.3.1
	github.com/libdns/ionos v1.3.0
	github.com/libdns/libdns v1.1.1
	github.com/libdns/linode v0.5.0
	github.com/libdns/namecheap v1.0.0
	github.com/libdns/netcup v1.0.0
	github.com/libdns/ovh v1.1.1
	github.com/libdns/porkbun v1.1.0
	github.com/libdns/rfc2136 v1.0.1
	github.com/libdns/route53 v1.6.3
	github.com/libdns/scaleway v0.3.1
	github.com/libdns/vultr/v2 v2.0.4
	github.com/maruel/panicparse/v2 v2.5.0
	github.com/miekg/dns v1.1.74
	github.com/nathanaelle/syslog5424/v2 v2.0.5
	github.com/oapi-codegen/runtime v1.10.0
	github.com/rs/cors v1.11.1
	github.com/rubyist/circuitbreaker v2.2.1+incompatible
	github.com/shirou/gopsutil v3.21.11+incompatible
	github.com/sirupsen/logrus v1.10.2
	github.com/stretchr/testify v1.12.1
	go.uber.org/automaxprocs v1.6.0
	golang.org/x/mod v0.44.0
	golang.org/x/net v0.65.0
	golang.org/x/sys v0.51.0
	gopkg.in/yaml.v2 v2.4.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	cloud.google.com/go/auth v0.24.8 // indirect
	cloud.google.com/go/auth/oauth2adapt v0.3.1 // indirect
	cloud.google.com/go/compute/metadata v0.10.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azcore v1.24.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azidentity v1.15.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/internal v1.13.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/dns/armdns v1.2.0 // indirect
	github.com/AzureAD/microsoft-authentication-library-for-go v1.10.1 // indirect
	github.com/apapsch/go-jsonmerge/v2 v2.0.0 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.15 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.18 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.18 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.18 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.30 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.18 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53 v1.75.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.16.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.41.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.46.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.57.1 // indirect
	github.com/aws/smithy-go v1.31.0 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/boombuler/barcode v1.1.1 // indirect
	github.com/cenk/backoff v2.2.1+incompatible // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/digitalocean/godo v1.256.0 // indirect
	github.com/facebookgo/clock v0.0.0-20150410010913-600d898af40a // indirect
	github.com/felixge/httpsnoop v1.1.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/go-openapi/analysis v1.0.4 // indirect
	github.com/go-openapi/core/json v0.0.5 // indirect
	github.com/go-openapi/go-yaml v0.0.6 // indirect
	github.com/go-openapi/jsonpointer v1.0.4 // indirect
	github.com/go-openapi/jsonreference v1.0.4 // indirect
	github.com/go-openapi/loads v0.26.1 // indirect
	github.com/go-openapi/spec v1.0.4 // indirect
	github.com/go-openapi/swag v0.29.3 // indirect
	github.com/go-openapi/swag/conv v0.30.1 // indirect
	github.com/go-openapi/swag/fileutils v0.30.1 // indirect
	github.com/go-openapi/swag/jsonutils v0.30.1 // indirect
	github.com/go-openapi/swag/loading v0.30.1 // indirect
	github.com/go-openapi/swag/mangling v0.30.1 // indirect
	github.com/go-openapi/swag/pools v0.30.1 // indirect
	github.com/go-openapi/swag/stringutils v0.30.1 // indirect
	github.com/go-openapi/swag/typeutils v0.30.1 // indirect
	github.com/go-openapi/swag/yamlutils v0.30.1 // indirect
	github.com/go-openapi/validate v1.0.6 // indirect
	github.com/go-resty/resty/v2 v2.17.2 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/gofrs/flock v0.13.2 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/google/go-querystring v1.2.0 // indirect
	github.com/google/s2a-go v0.1.11 // indirect
	github.com/googleapis/enterprise-certificate-proxy v0.3.26 // indirect
	github.com/googleapis/gax-go/v2 v2.27.1 // indirect
	github.com/gorilla/mux v1.8.1 // indirect
	github.com/haproxytech/client-native/v5 v5.1.28 // indirect
	github.com/haproxytech/go-logger v1.1.0 // indirect
	github.com/haproxytech/go-method-gen v0.1.4 // indirect
	github.com/hashicorp/go-cleanhttp v0.5.2 // indirect
	github.com/hashicorp/go-retryablehttp v0.7.8 // indirect
	github.com/hetznercloud/hcloud-go/v2 v2.54.0 // indirect
	github.com/kballard/go-shellquote v0.0.0-20180428030007-95032a82bc51 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/kylelemons/godebug v1.1.0 // indirect
	github.com/lestrrat-go/strftime v1.2.3 // indirect
	github.com/linode/linodego v1.69.1 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/oklog/ulid/v2 v2.1.2 // indirect
	github.com/ovh/go-ovh v1.10.0 // indirect
	github.com/pbnjay/memory v0.0.0-20210728143218-7b4eea64cf58 // indirect
	github.com/peterbourgon/g2s v0.0.0-20170223122336-d4e7ad98afea // indirect
	github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/pquerna/otp v1.5.0 // indirect
	github.com/prometheus/client_golang v1.25.0 // indirect
	github.com/prometheus/client_model v0.6.3 // indirect
	github.com/prometheus/common v0.72.0 // indirect
	github.com/prometheus/procfs v0.23.0 // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/scaleway/scaleway-sdk-go v1.43.0 // indirect
	github.com/tklauser/go-sysconf v0.4.0 // indirect
	github.com/tklauser/numcpus v0.12.0 // indirect
	github.com/vultr/govultr/v3 v3.20.0 // indirect
	github.com/yusufpapurcu/wmi v1.2.4 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.73.0 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.yaml.in/yaml/v2 v2.4.5 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	go.yaml.in/yaml/v4 v4.0.0 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
	google.golang.org/api v0.319.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261214173527-5f09e1c32006 // indirect
	google.golang.org/grpc v1.86.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/ini.v1 v1.68.0 // indirect
	mvdan.cc/gofumpt v0.12.0 // indirect
)
