package extra

import (
	"log"
	"time"

	"github.com/bwmarrin/snowflake"
)

var loc = time.FixedZone("UTC-3", -3*3600)
var customEpoch = time.Date(2026, time.December, 16, 12, 0, 0, 0, loc)
var node *snowflake.Node
var err error

func SnowflakeBootstrap() {
	epochMilli := customEpoch.UnixNano() / 1e6
	snowflake.Epoch = epochMilli
	node, err = snowflake.NewNode(1)
	if err != nil {
		log.Panic(err)
	}
}

func NextSnowflake() uint64 {
	return uint64(node.Generate().Int64())
}
