module github.com/go-anyway/framework-config

go 1.25.4

require (
	github.com/go-anyway/framework-log v1.0.0
	github.com/go-anyway/framework-ratelimit v1.0.0
	gopkg.in/yaml.v3 v3.0.1
)

replace (
	github.com/go-anyway/framework-log => ../log
	github.com/go-anyway/framework-ratelimit => ../../optional/ratelimit
	github.com/go-anyway/framework-trace => ../../optional/trace
)
