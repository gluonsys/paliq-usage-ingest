package usage_file_ingester

import (
	"context"
	"fmt"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/paliq_errors"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

func (f *FileIngester) processChunk(ctx context.Context, companyID int64, bucket, key, jobID string, numberOfChunks int, chunkDo *chunk) error {
	chunkBytes, err := f.s3Client.ReadBytes(bucket, key, chunkDo.startByte, chunkDo.endByte)
	if err != nil {
		log.Error("Error from metrics_ingestion_s3 ", err)
		return err
	}
	chunkDo.metricGroupToFileMaxTimestamp = make(map[string]time.Time)
	chunkDo.metricGroupToFileMinTimestamp = make(map[string]time.Time)
	splitStrings := splitBytes(chunkBytes)

	startAt := 0
	if chunkDo.position == 1 && f.fileTypeExt == utils.FileTypeExtCsv { // First record is the header.
		startAt = 1
	}
	endAt := len(splitStrings) - 1
	if chunkDo.position != 1 {
		chunkDo.prefixBytes = []byte(strings.TrimSpace(splitStrings[0]))
		startAt++
	}
	if chunkDo.position != numberOfChunks {
		chunkDo.suffixBytes = []byte(strings.TrimSpace(splitStrings[len(splitStrings)-1]))
		endAt--
	}
	if chunkDo.done {
		log.Info("Already sent this chunk's full records to kinesis. Now only sending the boundaries.")
		return nil
	}

	batchCount := 0
	maxBatchSize := f.maxMetricsInRequest
	if maxBatchSize > endAt-startAt+1 {
		maxBatchSize = endAt - startAt
	}

	request := entities.PutMetricsRequest{JobID: jobID, RequestType: utils.MetricsLoadRequestTypeFileUpload}
	var metricRecords []*entities.MetricRecord
	request.Metrics = metricRecords
	sentRecords := 0
	missedRecords := 0
	for i := startAt; i <= endAt; i++ {
		recordBytes := []byte(strings.TrimSpace(splitStrings[i]))
		if len(recordBytes) != 0 {
			if strings.Contains(string(recordBytes), utils.WebkitBoundary) {
				log.Infof("Webkit Boundary found, %s", string(recordBytes))
				continue
			}
			metricRecord, err := f.getRecordParser(key)(recordBytes)
			if err != nil {
				return fmt.Errorf("%s: %w", paliq_errors.ErrInvalidJsonFileFormat, err)
			}

			if metricRecord.MeterGroup == nil {
				if metricRecord.MeterKey != nil {
					meterGroup := *metricRecord.MeterKey
					metricRecord.MeterGroup = &meterGroup
				}
			}

			chunkDo.updateChunkMeterGroupTimestamps(metricRecord)
			metricRecord.CompanyID = &companyID
			request.Metrics = append(request.Metrics, metricRecord)
			sentRecords++
			batchCount++
		} else {
			missedRecords++
		}
		if batchCount == maxBatchSize || i == endAt {
			batchCount = 0
			err := f.sendToKinesis(ctx, request)
			if err != nil {
				return fmt.Errorf("%s: %w", paliq_errors.ErrKinesisPutFailure, err)
			}
			chunkDo.metricRecordsCount = chunkDo.metricRecordsCount + len(request.Metrics)
			metricRecords = []*entities.MetricRecord{}
			request.Metrics = metricRecords
		}
	}
	return nil
}

func splitBytes(bytes []byte) []string {
	fullString := string(bytes)
	return strings.Split(fullString, "\n")
}
