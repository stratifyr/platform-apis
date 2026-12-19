package stores

import (
	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/http"
)

type JobTypeStore interface {
	List(ctx *gofr.Context) []JobType
}

const (
	LoadSecurities     = iota
	LoadSecurityValues = iota
	LoadSecurityStats
	LoadSecurityShares
	BackfillSecurityStats
	LoadIndices
	LoadIndexValues
	LoadIndexStats
	BackfillIndexStats
	LoadUsSecurities
	LoadUsSecurityValues
	LoadUsSecurityStats
	LoadUsSecurityShares
	BackfillUsSecurityStats
	LoadUsIndices
	LoadUsIndexValues
	LoadUsIndexStats
	BackfillUsIndexStats
)

type JobType int

type jobTypeStore struct{}

func NewJobTypeStore() *jobTypeStore {
	return &jobTypeStore{}
}

func (*jobTypeStore) List(_ *gofr.Context) []JobType {
	return []JobType{
		LoadSecurities,
		LoadSecurityValues,
		LoadSecurityStats,
		LoadSecurityShares,
		BackfillSecurityStats,
		LoadIndices,
		LoadIndexValues,
		LoadIndexStats,
		BackfillIndexStats,
		LoadUsSecurities,
		LoadUsSecurityValues,
		LoadUsSecurityStats,
		BackfillUsSecurityStats,
		LoadUsIndices,
		LoadUsIndexValues,
		LoadUsIndexStats,
		BackfillUsIndexStats,
	}
}

var jobTypeNames = map[JobType]string{ //nolint:gochecknoglobals // static display-name lookup
	LoadSecurities:          "LOAD_SECURITIES",
	LoadSecurityValues:      "LOAD_SECURITY_VALUES",
	LoadSecurityStats:       "LOAD_SECURITY_STATS",
	LoadSecurityShares:      "LOAD_SECURITY_SHARES",
	BackfillSecurityStats:   "BACKFILL_SECURITY_STATS",
	LoadIndices:             "LOAD_INDICES",
	LoadIndexValues:         "LOAD_INDEX_VALUES",
	LoadIndexStats:          "LOAD_INDEX_STATS",
	BackfillIndexStats:      "BACKFILL_INDEX_STATS",
	LoadUsSecurities:        "LOAD_US_SECURITIES",
	LoadUsSecurityValues:    "LOAD_US_SECURITY_VALUES",
	LoadUsSecurityStats:     "LOAD_US_SECURITY_STATS",
	LoadUsSecurityShares:    "LOAD_US_SECURITY_SHARES",
	BackfillUsSecurityStats: "BACKFILL_US_SECURITY_STATS",
	LoadUsIndices:           "LOAD_US_INDICES",
	LoadUsIndexValues:       "LOAD_US_INDEX_VALUES",
	LoadUsIndexStats:        "LOAD_US_INDEX_STATS",
	BackfillUsIndexStats:    "BACKFILL_US_INDEX_STATS",
}

func (m JobType) String() string {
	return jobTypeNames[m]
}

var jobTypeValues = map[string]JobType{ //nolint:gochecknoglobals // static reverse lookup
	"LOAD_SECURITIES":            LoadSecurities,
	"LOAD_SECURITY_VALUES":       LoadSecurityValues,
	"LOAD_SECURITY_STATS":        LoadSecurityStats,
	"LOAD_SECURITY_SHARES":       LoadSecurityShares,
	"BACKFILL_SECURITY_STATS":    BackfillSecurityStats,
	"LOAD_INDICES":               LoadIndices,
	"LOAD_INDEX_VALUES":          LoadIndexValues,
	"LOAD_INDEX_STATS":           LoadIndexStats,
	"BACKFILL_INDEX_STATS":       BackfillIndexStats,
	"LOAD_US_SECURITIES":         LoadUsSecurities,
	"LOAD_US_SECURITY_VALUES":    LoadUsSecurityValues,
	"LOAD_US_SECURITY_STATS":     LoadUsSecurityStats,
	"LOAD_US_SECURITY_SHARES":    LoadUsSecurityShares,
	"BACKFILL_US_SECURITY_STATS": BackfillUsSecurityStats,
	"LOAD_US_INDICES":            LoadUsIndices,
	"LOAD_US_INDEX_VALUES":       LoadUsIndexValues,
	"LOAD_US_INDEX_STATS":        LoadUsIndexStats,
	"BACKFILL_US_INDEX_STATS":    BackfillUsIndexStats,
}

func JobTypeFromString(str string) (JobType, error) {
	jobType, ok := jobTypeValues[str]
	if !ok {
		return 0, http.ErrorEntityNotFound{Name: "job-types", Value: str}
	}

	return jobType, nil
}
