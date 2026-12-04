package cgroup

import (
	"path"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCgroup_MemoryStat(t *testing.T) {
	cgRoot = "fixtures/cgroup"
	cg2Root = "fixtures/cgroup"

	cg, _ := NewFromProcessCgroupFile(path.Join("fixtures/proc/100/cgroup"))
	stat := cg.MemoryStat()
	assert.Equal(t, uint64(0), stat.Limit)
	assert.Nil(t, stat.WorkingSet, "v1 without memory.usage_in_bytes")

	cg, _ = NewFromProcessCgroupFile(path.Join("fixtures/proc/200/cgroup"))
	stat = cg.MemoryStat()
	assert.Equal(t, uint64(14775123968), stat.RSS)
	assert.Equal(t, uint64(3206844416), stat.Cache)
	assert.Equal(t, uint64(21474836480), stat.Limit)
	assert.Equal(t, uint64(16000000000-1601998848), *stat.WorkingSet, "v1: usage_in_bytes - total_inactive_file")

	cg, _ = NewFromProcessCgroupFile(path.Join("fixtures/proc/400/cgroup"))
	stat = cg.MemoryStat()
	assert.Equal(t, uint64(44892160+0), stat.RSS)
	assert.Equal(t, uint64(1044480), stat.Cache)
	assert.Equal(t, uint64(0), stat.Limit)
	assert.Equal(t, uint64(48648192-159744), *stat.WorkingSet, "v2: memory.current - inactive_file")

	cg, _ = NewFromProcessCgroupFile(path.Join("fixtures/proc/500/cgroup"))
	stat = cg.MemoryStat()
	assert.Equal(t, uint64(75247616+4038656), stat.RSS)
	assert.Equal(t, uint64(50835456), stat.Cache)
	assert.Equal(t, uint64(4294967296), stat.Limit)
	assert.Equal(t, uint64(131047424-50204672), *stat.WorkingSet)

	cg, _ = NewFromProcessCgroupFile(path.Join("fixtures/proc/550/cgroup"))
	stat = cg.MemoryStat()
	assert.Equal(t, uint64(3637248+2703360), stat.RSS)
	assert.Equal(t, uint64(7299072), stat.Cache)
	assert.Equal(t, uint64(0), stat.Limit)
	assert.Equal(t, uint64(10485760-3514368), *stat.WorkingSet)

	cg, _ = NewFromProcessCgroupFile(path.Join("fixtures/proc/1000/cgroup"))
	stat, err := cg.memoryStatV1()
	assert.NoError(t, err)
	assert.Nil(t, stat)

}

func TestWorkingSet(t *testing.T) {
	assert.Equal(t, uint64(700), *workingSet(1000, 300))
	assert.Equal(t, uint64(0), *workingSet(300, 300))
	// inactive_file can briefly exceed usage; cAdvisor clamps to zero.
	assert.Equal(t, uint64(0), *workingSet(300, 1000))
}
