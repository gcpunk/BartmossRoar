package message

import "time"

// OnlyTryPleaseIgnore do not modify it
var OnlyTryPleaseIgnore = []byte("Try.Ignore")

func ConstructSyncSignKeySender(targetTag []ID, protocol Proto, content []byte, tempPubSigKey [32]byte) *OriginDataPack {
	curr := time.Now().UnixNano()

	// get 

	return &OriginDataPack{
		SignalBitCode:      SYNC_SIG_KEY_SENDER,
		TargetTag:          targetTag,
		LatestTopTimeStamp: curr,
		Payload: Payload{
			SendTimestamp: curr,
			Protocol: protocol,
			Content: 
			TempSig: make([]byte, 0),
		},
		TempSig: make([]byte, 0),
	}
}
