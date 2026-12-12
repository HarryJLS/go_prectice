package worker

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// SnowflakeGenerator 雪花ID生成器
type SnowflakeGenerator struct {
	mutex     sync.Mutex
	machineID int64
	sequence  int64
	lastTime  int64
	epoch     int64
}

// NewSnowflakeGenerator 创建新的雪花ID生成器
func NewSnowflakeGenerator(machineID int64) *SnowflakeGenerator {
	// 自定义纪元时间戳 (2023-01-01 00:00:00 UTC)
	epoch := int64(1672531200000)

	return &SnowflakeGenerator{
		machineID: machineID & 0x3FF, // 10位机器ID
		sequence:  0,
		lastTime:  0,
		epoch:     epoch,
	}
}

// Generate 生成雪花ID
func (sg *SnowflakeGenerator) Generate() (int64, error) {
	sg.mutex.Lock()
	defer sg.mutex.Unlock()

	now := time.Now().UnixMilli()

	if now < sg.lastTime {
		return 0, fmt.Errorf("clock moved backwards")
	}

	if now == sg.lastTime {
		sg.sequence = (sg.sequence + 1) & 0xFFF // 12位序列号
		if sg.sequence == 0 {
			// 序列号用完，等待下一毫秒
			for now <= sg.lastTime {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		sg.sequence = 0
	}

	sg.lastTime = now

	// 组装雪花ID: 时间戳(42位) + 机器ID(10位) + 序列号(12位)
	id := ((now - sg.epoch) << 22) | (sg.machineID << 12) | sg.sequence

	return id, nil
}

// GenerateRandom 生成随机雪花ID（用于演示）
func (sg *SnowflakeGenerator) GenerateRandom() int64 {
	// 生成随机的时间戳偏移
	maxOffset, _ := rand.Int(rand.Reader, big.NewInt(1000000))
	timeOffset := maxOffset.Int64()

	// 生成随机序列号
	maxSeq, _ := rand.Int(rand.Reader, big.NewInt(4095))
	sequence := maxSeq.Int64()

	now := time.Now().UnixMilli()

	// 组装随机雪花ID
	id := ((now - sg.epoch + timeOffset) << 22) | (sg.machineID << 12) | sequence

	return id
}
