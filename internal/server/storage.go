package server

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/qbradq/brads-mud/internal/game"
	"go.etcd.io/bbolt"
)

var (
	ErrLeased = errors.New("storage object already leased")
)

// db is the top-level bbolt database.
var db *bbolt.DB

// StorageRecord is the standardized data structure stored in the database.
type StorageRecord struct {
	// Sub is the subscription string from Google that uniquely identifies this
	// user. This is used as the key for every record value.
	Sub string `json:"sub"`
	// Player is the game.Player object.
	Player *game.Player `json:"player"`
}

// newRecord returns a new, default value Record.
func newRecord() *StorageRecord {
	return &StorageRecord{
		Player: game.NewPlayer(),
	}
}

// recordLeases is a collection of all active records and their leases.
var recordLeases = map[string]struct{}{}

// rlm is the RWMutex for recordLeases.
var rlm sync.RWMutex

// storageInit starts the storage system.
func storageInit() error {
	var err error
	db, err = bbolt.Open(envString("STORAGE_PATH", "./data.db"), 0600, &bbolt.Options{
		Timeout: time.Second,
	})
	return err
}

// storageKill stops the storage system.
func storageKill() {
	if db != nil {
		db.Close()
	}
}

// storageGetLease attempts to fetch the named object. This will fail if the
// object is already leased. If the object does not exist, a new one is created.
func storageGetLease(sub string) (*StorageRecord, error) {
	// Check lease
	rlm.Lock()
	_, leased := recordLeases[sub]
	if leased {
		return nil, ErrLeased
	}
	recordLeases[sub] = struct{}{}
	rlm.Unlock()
	// Grab raw data
	var d []byte = nil
	var r = newRecord()
	db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(sub))
		if b == nil {
			return nil
		}
		d = b.Get([]byte("record"))
		return nil
	})
	if d == nil {
		return r, nil
	}
	if err := json.Unmarshal(d, r); err != nil {
		return nil, err
	}
	return r, nil
}

// storageReleaseLease releases the lease on the named object, if any.
func storageReleaseLease(sub string, r *StorageRecord) error {
	d, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err := db.Update(func(tx *bbolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte(sub))
		if err != nil {
			return err
		}
		return b.Put([]byte("record"), d)
	}); err != nil {
		return err
	}
	rlm.Lock()
	delete(recordLeases, sub)
	rlm.Unlock()
	return nil
}
