package usage_file_ingester

import (
	"context"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/utils"
	"sort"
	"strconv"

	log "github.com/sirupsen/logrus"
)

func (f *FileIngester) processBoundaries(ctx context.Context, companyID int64, chunks []*chunk, totalJobChunks int, jobID string, job *entities.TypedJob) error {
	log.Info("Begin ProcessBoundaries..., length of chunks received: ", len(chunks))
	var processableBoundaries []int
	doneBoundaries := ""
	chunkMap := make(map[int]*chunk)
	sort.Slice(chunks, func(i, j int) bool {
		return chunks[i].position < chunks[j].position
	})
	chunksLength := len(chunks)

	for i := 0; i < chunksLength; i++ {
		chunkMap[i+1] = chunks[i]
		if i < chunksLength-1 && chunks[i].position+1 == chunks[i+1].position {
			processableBoundaries = append(processableBoundaries, chunks[i].position)
		}
	}
	processedBoundaries := 0
	var err error
	err = nil
	request := &entities.PutMetricsRequest{JobID: jobID, RequestType: utils.MetricsLoadRequestTypeFileUpload}
	request.JobID = jobID
	var metricRecords []*entities.MetricRecord

	for _, boundary := range processableBoundaries {
		leftChunk := chunkMap[boundary]
		rightChunk := chunkMap[boundary+1]
		if metricRecord, err := f.buildBoundaryRecord(leftChunk, rightChunk); err == nil {
			processedBoundaries++
			metricRecord.CompanyID = &companyID
			metricRecords = append(metricRecords, metricRecord)
			if doneBoundaries == "" {
				doneBoundaries = strconv.Itoa(boundary)
			} else {
				doneBoundaries = doneBoundaries + "," + strconv.Itoa(boundary)
			}
		} else {
			log.Errorf("parsing boundary json %v", err)
		}
	}
	request.Metrics = metricRecords
	if doneBoundaries != "" {
		err = f.sendToKinesis(ctx, *request)
		if err != nil {
			log.Errorf("sending boundary json %v", err)
			return err
		}
		f.mergeBoundariesMeterGroupTimestamps(request.Metrics)
		f.fileMetricRecordsCount = f.fileMetricRecordsCount + len(request.Metrics)
		job.DetailedStatus.LocationMap[job_control.LocationS3Ingest][job_control.LocationS3IngestBoundariesDone] = doneBoundaries
		job.Status = job_control.JobStatusDone
	}
	log.Infof("ProcessableBoundaries: %d,  ProcessedBoundaries:%d", len(processableBoundaries), processedBoundaries)
	log.Info("End ProcessBoundaries...")
	return err
}

func (f *FileIngester) buildBoundaryRecord(leftChunk, rightChunk *chunk) (*entities.MetricRecord, error) {
	var boundary []byte
	boundary = append(boundary, leftChunk.suffixBytes...)
	boundary = append(boundary, rightChunk.prefixBytes...)
	metricRecord, err := f.getRecordParser(leftChunk.key)(boundary)
	if err != nil {
		log.Errorf("error unmarshalling boundary.. %s", err)
		return nil, err
	}
	return metricRecord, nil
}
