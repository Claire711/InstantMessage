package utils

import (
	"errors"
	"strconv"
	"sync"
	"time"
)

const (
	workerIDBits     = 5
	datacenterIDBits = 5
	sequenceBits     = 12

	workerIDShift      = sequenceBits
	datacenterIDShift  = sequenceBits + workerIDBits
	timestampLeftShift = sequenceBits + workerIDBits + datacenterIDBits
	sequenceMask       = -1 ^ (-1 << sequenceBits)

	// 2020-01-01 00:00:00 UTC
	epoch = int64(1577836800000)
)

type Snowflake struct {
	mu            sync.Mutex
	lastTimestamp int64
	workerID      int64
	datacenterID  int64
	sequence      int64
}

var snowflake *Snowflake
var once sync.Once

// GetSnowflake 获取单例Snowflake
func GetSnowflake(workerID, datacenterID int64) *Snowflake {
	once.Do(func() {
		snowflake = &Snowflake{
			lastTimestamp: -1,
			workerID:      workerID,
			datacenterID:  datacenterID,
			sequence:      0,
		}
	})
	return snowflake
}

// GenerateSnowflakeID 生成唯一ID
func GenerateSnowflakeID() int64 {
	snowflake := GetSnowflake(1, 1) // 默认使用固定的workerID和datacenterID
	snowflake.mu.Lock()
	defer snowflake.mu.Unlock()

	timestamp := time.Now().UnixNano()/1e6 - epoch

	if timestamp < snowflake.lastTimestamp {
		panic(errors.New("时钟向后移动，拒绝生成ID " + strconv.FormatInt(snowflake.lastTimestamp-timestamp, 10) + " 毫秒"))
	}

	if timestamp == snowflake.lastTimestamp {
		snowflake.sequence = (snowflake.sequence + 1) & sequenceMask
		if snowflake.sequence == 0 {
			// 序列号溢出，等待下一毫秒
			timestamp = snowflake.waitNextMillis(snowflake.lastTimestamp)
		}
	} else {
		snowflake.sequence = 0
	}

	snowflake.lastTimestamp = timestamp

	return ((timestamp) << timestampLeftShift) |
		(snowflake.datacenterID << datacenterIDShift) |
		(snowflake.workerID << workerIDShift) |
		snowflake.sequence
}

// waitNextMillis 等待下一毫秒
func (s *Snowflake) waitNextMillis(lastTimestamp int64) int64 {
	timestamp := time.Now().UnixNano()/1e6 - epoch
	for timestamp <= lastTimestamp {
		timestamp = time.Now().UnixNano()/1e6 - epoch
	}
	return timestamp
}
