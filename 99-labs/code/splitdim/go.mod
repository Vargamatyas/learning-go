module splitdim

go 1.19

require github.com/stretchr/testify v1.12.1

require (
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	kvstore v0.0.0
	resilient v0.0.0
)

replace kvstore => ../kvstore

replace transactionlog => ../transactionlog

replace resilient => ../resilient
