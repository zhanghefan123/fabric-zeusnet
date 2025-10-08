module github.com/zhanghefan123/fabric-zeusnet

require (
	github.com/gin-gonic/gin v1.10.1
	github.com/hyperledger-labs/SmartBFT v0.0.0-20240916013553-852e5be5889b
	go.etcd.io/etcd/client/v3 v3.5.0
	github.com/hyperledger/fabric v0.0.0
)

replace (
	github.com/hyperledger-labs/SmartBFT v0.0.0-20240916013553-852e5be5889b => ../fabric-3.0.0/bft-smart
	github.com/hyperledger/fabric v0.0.0 => ../fabric-3.0.0
)