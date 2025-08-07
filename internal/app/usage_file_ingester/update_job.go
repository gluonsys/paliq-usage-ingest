package usage_file_ingester

import (
	"context"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/entities"
	"strconv"
	"strings"
)

// This goroutine updates the job status for S3 ingest.
func (f *FileIngester) jobUpdater(ctx context.Context, companyID int64, jobID string, totalChunks int, done <-chan *chunk, chunksDoneForward chan *chunk, job *entities.TypedJob) {
	totalNotErrored := totalChunks
	totalDone := 0
	totalRecordsDone := 0
	doneChunks := ""
	updateJobStatusEverySoManyChunksDone := 50

	for {
		select {
		case chunkMessage := <-done:
			if !chunkMessage.done {
				totalNotErrored--
			} else {
				totalDone++
				chunksDoneForward <- chunkMessage
				totalRecordsDone = totalRecordsDone + chunkMessage.metricRecordsCount
				if strings.TrimSpace(doneChunks) == "" {
					doneChunks = strconv.Itoa(chunkMessage.position)
				} else {
					doneChunks = doneChunks + "," + strconv.Itoa(chunkMessage.position)
				}
				if totalDone%updateJobStatusEverySoManyChunksDone == 0 {
					f.updateProcessChunkJobStatus(job, doneChunks, false)
				}
			}
			if totalDone == totalNotErrored {
				close(chunksDoneForward)
				log.Infof("records sent to kinesis via chunks:%d  and notErredChunks:%d ", totalRecordsDone, totalNotErrored)
				f.updateProcessChunkJobStatus(job, doneChunks, totalNotErrored != totalChunks)
			}
		}
	}
}
