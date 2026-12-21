package message

import "time"

// OnlyTryPleaseIgnore do not modify it
var OnlyTryPleaseIgnore = []byte("Try.Ignore")

// ConstructSyncSignKey send sign key, instead of root sign key mldsa87
// targetTag: help reduce the bandwidth
// protocol: clarify how handler should be sent to
// content: legal struct that can be solved by program
// tempPubSigKey: help protect id secret, from key_manager with FreshWithKDF()
func ConstructSyncSignKey(targetTag []ID, protocol Proto, content SyncSignKey, tempPubSigKey []byte) *OriginDataPack {
	curr := time.Now().UnixNano()
	content 

	orig := OriginDataPack{
		SignalBitCode: SYNC_SIG_KEY,
		TargetTag: targetTag,
		LatestTopTimeStamp: curr,
		Payload: Payload{
			SendTimestamp: curr,
			Protocol: protocol,
			Content: content,

		},
		TempSig: a,
	}
}
