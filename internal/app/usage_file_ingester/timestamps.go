package usage_file_ingester

import (
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
)

func (c *chunk) updateChunkMeterGroupTimestamps(rec *entities.MetricRecord) {
	currentMinTimestamp, found := c.metricGroupToFileMinTimestamp[*rec.MeterGroup]
	if !found {
		c.metricGroupToFileMinTimestamp[*rec.MeterGroup] = rec.Time
	} else {
		c.metricGroupToFileMinTimestamp[*rec.MeterGroup] = utils.Min(currentMinTimestamp, rec.Time)
	}

	currentMaxTimestamp, found := c.metricGroupToFileMaxTimestamp[*rec.MeterGroup]
	if !found {
		c.metricGroupToFileMaxTimestamp[*rec.MeterGroup] = rec.Time
	} else {
		c.metricGroupToFileMaxTimestamp[*rec.MeterGroup] = utils.Max(currentMaxTimestamp, rec.Time)
	}
}

func (f *FileIngester) updateFileMeterGroupTimestamps(chunk *chunk) {
	chunkMinTimestamps := chunk.metricGroupToFileMinTimestamp
	f.fileMetricRecordsCount = f.fileMetricRecordsCount + chunk.metricRecordsCount
	for metricGroup, timestamp := range chunkMinTimestamps {
		currentMinTimestamp, found := f.metricGroupToFileMinTimestamp[metricGroup]
		if !found {
			f.metricGroupToFileMinTimestamp[metricGroup] = timestamp
		} else {
			f.metricGroupToFileMinTimestamp[metricGroup] = utils.Min(currentMinTimestamp, timestamp)
		}
	}

	chunkMaxTimestamps := chunk.metricGroupToFileMaxTimestamp
	for metricGroup, timestamp := range chunkMaxTimestamps {
		currentMinTimestamp, found := f.metricGroupToFileMaxTimestamp[metricGroup]
		if !found {
			f.metricGroupToFileMaxTimestamp[metricGroup] = timestamp
		} else {
			f.metricGroupToFileMaxTimestamp[metricGroup] = utils.Max(currentMinTimestamp, timestamp)
		}
	}
}

func (f *FileIngester) mergeBoundariesMeterGroupTimestamps(metricRecords []*entities.MetricRecord) {
	log.Info("mergeBoundariesMeterGroupTimestamps called..")
	for _, metricRecord := range metricRecords {
		currentMinTimestamp, found := f.metricGroupToFileMinTimestamp[*metricRecord.MeterGroup]
		if !found {
			f.metricGroupToFileMinTimestamp[*metricRecord.MeterGroup] = metricRecord.Time
		} else {
			f.metricGroupToFileMinTimestamp[*metricRecord.MeterGroup] = utils.Min(currentMinTimestamp, metricRecord.Time)
		}

		currentMaxTimestamp, found := f.metricGroupToFileMaxTimestamp[*metricRecord.MeterGroup]
		if !found {
			f.metricGroupToFileMaxTimestamp[*metricRecord.MeterGroup] = metricRecord.Time
		} else {
			f.metricGroupToFileMaxTimestamp[*metricRecord.MeterGroup] = utils.Max(currentMaxTimestamp, metricRecord.Time)
		}
	}
}
