package fwdhost

import (
	"github.com/txn2/txeh"
)

func BackupHostFile(hostFile *txeh.Hosts, forceRefresh bool) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func RemoveAllocatedHosts() error { _ = "STUB: not implemented"; return nil }

func isKubefwdIP(ipStr string) bool { _ = "STUB: not implemented"; return false }

func CountStaleEntries(hostFile *txeh.Hosts) int { _ = "STUB: not implemented"; return 0 }

func PurgeStaleIps(hostFile *txeh.Hosts) (int, error) { _ = "STUB: not implemented"; return 0, nil }
