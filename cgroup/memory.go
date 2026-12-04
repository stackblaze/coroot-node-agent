package cgroup

import (
	"path"

	"github.com/coroot/coroot-node-agent/common"
)

const maxMemory = 1 << 62

type MemoryStat struct {
	RSS   uint64
	Cache uint64
	Limit uint64
	// WorkingSet is what the kubelet and cAdvisor call the container's
	// working set: total usage minus inactive page cache. Nil when the
	// usage file can't be read.
	WorkingSet *uint64
}

// workingSet follows cAdvisor: usage minus inactive_file, never below zero.
func workingSet(usage, inactiveFile uint64) *uint64 {
	ws := uint64(0)
	if usage > inactiveFile {
		ws = usage - inactiveFile
	}
	return &ws
}

func (cg *Cgroup) MemoryStat() *MemoryStat {
	mem := cg.subsystems["memory"]
	if mem == "" {
		st, _ := cg.memoryStatV2()
		return st
	}
	st, _ := cg.memoryStatV1()
	return st
}

func (cg *Cgroup) memoryStatV1() (*MemoryStat, error) {
	if cg.subsystems["memory"] == "" {
		return nil, nil
	}
	vars, err := readVariablesFromFile(path.Join(cgRoot, "memory", cg.subsystems["memory"], "memory.stat"))
	if err != nil {
		return nil, err
	}
	limit, err := common.ReadUintFromFile(path.Join(cgRoot, "memory", cg.subsystems["memory"], "memory.limit_in_bytes"))
	if err != nil {
		return nil, err
	}
	if limit > maxMemory {
		limit = 0
	}
	// Note from https://www.kernel.org/doc/Documentation/cgroup-v1/memory.txt:
	// Only anonymous and swap cache memory is listed as part of 'rss' stat.
	//	This should not be confused with the true 'resident set size' or the
	//	amount of physical memory used by the cgroup.
	//	'rss + mapped_file" will give you resident set size of cgroup.
	//	(Note: file and shmem may be shared among other cgroups. In that case,
	//	 mapped_file is accounted only when the memory cgroup is owner of page
	//	 cache.)
	st := &MemoryStat{
		RSS:   vars["total_rss"] + vars["total_mapped_file"],
		Cache: vars["total_cache"],
		Limit: limit,
	}
	if usage, err := common.ReadUintFromFile(path.Join(cgRoot, "memory", cg.subsystems["memory"], "memory.usage_in_bytes")); err == nil {
		st.WorkingSet = workingSet(usage, vars["total_inactive_file"])
	}
	return st, nil
}

func (cg *Cgroup) memoryStatV2() (*MemoryStat, error) {
	if cg.subsystems[""] == "" {
		return nil, nil
	}
	vars, err := readVariablesFromFile(path.Join(cg2Root, cg.subsystems[""], "memory.stat"))
	if err != nil {
		return nil, err
	}
	limit, _ := common.ReadUintFromFile(path.Join(cg2Root, cg.subsystems[""], "memory.max"))
	st := &MemoryStat{
		RSS:   vars["anon"] + vars["file_mapped"],
		Cache: vars["file"],
		Limit: limit,
	}
	if current, err := common.ReadUintFromFile(path.Join(cg2Root, cg.subsystems[""], "memory.current")); err == nil {
		st.WorkingSet = workingSet(current, vars["inactive_file"])
	}
	return st, nil
}
