package black_list_related

import "sync"

var (
	UpdateBlackListMutex = sync.Mutex{}
	StepDownBlackList    = make(map[string]bool)
)
