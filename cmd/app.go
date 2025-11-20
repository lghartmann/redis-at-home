package cmd

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ConfirmCollectionWipeRequest struct {
	Key        string `json:"key"`
	Collection string `json:"collection"`
}

type ConfirmWipeRequest struct {
	Key string `json:"key"`
}

type CacheData struct {
	Data     any       `json:"data"`
	ExpireAt time.Time `json:"expireAt"`
}

type RedisAtHome struct {
	cache      map[string]map[string]CacheData
	expireTime int
	wipeKey    uuid.UUID
}

type Redis interface {
	Get(collection, key string) (any, error)
	Set(collection, key string, val any) bool
	RequestWipeKey() string
	WipeCollection(uuid, collection string) error
	Wipe(uuid string) error
}

func New(expireTime int) Redis {
	r := &RedisAtHome{
		expireTime: expireTime,
		cache:      map[string]map[string]CacheData{},
	}

	go func() {
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			r.cleanExpiredCache()
		}
	}()

	return r
}

func (r *RedisAtHome) Set(collection, key string, val any) bool {
	_, ok := r.cache[collection]
	if !ok {
		fmt.Printf("[warning] no %s collection found\r\n", collection)
		r.cache[collection] = map[string]CacheData{}
	}

	_, ok = r.cache[collection]
	if ok {
		fmt.Printf("[warning] value already found for %s key\r\n", key)
	}

	r.cache[collection][key] = CacheData{
		Data:     val,
		ExpireAt: time.Now().Add(time.Duration(r.expireTime) * time.Minute),
	}
	return true
}

func (r *RedisAtHome) Get(collection, key string) (any, error) {
	col, ok := r.cache[collection]
	if !ok {
		return nil, fmt.Errorf("[error] no %s collection found", collection)
	}

	v, ok := col[key]
	if !ok {
		return nil, fmt.Errorf("[error] no value found for key %s", key)
	}

	return v.Data, nil
}

func (r *RedisAtHome) RequestWipeKey() string {
	uuid := uuid.New()
	r.wipeKey = uuid

	return uuid.String()
}

func (r *RedisAtHome) WipeCollection(id, collection string) error {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("invalid key: %s", err)
	}
	if parsed == r.wipeKey {
		delete(r.cache, collection)
		fmt.Printf("[wipe] collection '%s' wiped\r\n", collection)
		r.wipeKey = uuid.Nil
	}
	return nil
}

func (r *RedisAtHome) Wipe(id string) error {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("invalid key: %s", err)
	}
	if parsed == r.wipeKey {
		for collection := range r.cache {
			delete(r.cache, collection)
		}
		fmt.Printf("[wipe] entire cache wiped\r\n")
		r.wipeKey = uuid.Nil
	}
	return nil
}

func (r *RedisAtHome) cleanExpiredCache() {
	r.Size()
	now := time.Now()
	for collection, table := range r.cache {
		for key, data := range table {
			if now.After(data.ExpireAt) {
				delete(r.cache[collection], key)
				fmt.Printf("[cleanup] expired key '%s' removed from collection '%s'\r\n", key, collection)
			}
		}

		if len(r.cache[collection]) == 0 {
			delete(r.cache, collection)
			fmt.Printf("[cleanup] empty collection '%s' removed\r\n", collection)
		}
	}
}

func (r *RedisAtHome) Size() {
	totalBytes := 0
	for col, table := range r.cache {
		fmt.Printf("Collection: %s\r\n", col)
		colBytes := 0
		for _, v := range table {
			data, err := json.Marshal(v)
			if err != nil {
				continue
			}
			colBytes += len(data)
		}
		totalBytes += colBytes
		colMB := float64(colBytes) / (1024 * 1024)
		fmt.Printf("    - length: %d bytes\r\n", colBytes)
		fmt.Printf("    - MEM: %.4f MB\r\n", colMB)
	}
	totalMB := float64(totalBytes) / (1024 * 1024)
	fmt.Printf("    - total: %.4f bytes\r\n", totalMB)
}
