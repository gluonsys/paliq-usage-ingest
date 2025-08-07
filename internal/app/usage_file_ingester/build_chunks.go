package usage_file_ingester

import (
	"context"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"sort"
	"strconv"
	"strings"
)

func (f *FileIngester) chunks(ctx context.Context, job *entities.TypedJob, fileSizeBytes int) []*chunk {
	detailedStatus := job.DetailedStatus
	if detailedStatus == nil {
		return f.intializeChunks(ctx, job, fileSizeBytes)
	}
	totalChunks, found := detailedStatus.LocationMap[job_control.LocationS3Ingest][job_control.LocationS3IngestChunksCount]
	if !found {
		return f.intializeChunks(ctx, job, fileSizeBytes)
	}
	chunksTotal, err := strconv.Atoi(totalChunks)
	if err != nil {
		return f.intializeChunks(ctx, job, fileSizeBytes)
	}
	doneChunks, found := detailedStatus.LocationMap[job_control.LocationS3Ingest][job_control.LocationS3IngestChunksDone]
	if !found { // Implies boundaries not done as well, and we can reinitialize the chunks.
		return f.intializeChunks(ctx, job, fileSizeBytes)
	}

	chunksDone, err := convertToSortedIntArray(doneChunks)

	if err != nil {
		return f.intializeChunks(ctx, job, fileSizeBytes)
	}
	return f.buildRetryChunks(chunksDone, nil, chunksTotal, fileSizeBytes)
}

func (f *FileIngester) buildRetryChunks(chunksDone, boundariesDone []int, chunksTotal, fileSizeBytes int) []*chunk {
	doneChunks := make(map[int]bool)
	doneBoundaries := make(map[int]bool)
	readChunks := make(map[int]bool)
	var readChunksIndices []int
	for _, chunkDone := range chunksDone {
		doneChunks[chunkDone] = true
	}
	for _, boundaryDone := range boundariesDone {
		doneBoundaries[boundaryDone] = true
	}
	for i := 1; i <= chunksTotal; i++ {
		_, found := doneChunks[i]
		if !found {
			readChunks[i] = true
		} else if i < chunksTotal { // Boundaries go from 1 to chunksTotal - 1
			_, found := doneBoundaries[i]
			if !found {
				readChunks[i] = true
				readChunks[i+1] = true
			}
		}
	}
	for index, _ := range readChunks {
		readChunksIndices = append(readChunksIndices, index)
	}
	sort.Slice(readChunksIndices, func(i, j int) bool {
		return readChunksIndices[i] < readChunksIndices[j]
	})

	chunks := f.buildChunksFromIndices(readChunksIndices, fileSizeBytes)
	for index, chunk := range chunks {
		_, done := doneChunks[index+1]
		if done {
			chunk.done = true
		}
	}
	return chunks
}

func convertToSortedIntArray(commaSeparated string) ([]int, error) {
	var ints []int
	splitStings := strings.Split(commaSeparated, ",")
	for _, splitString := range splitStings {
		intVal, err := strconv.Atoi(splitString)
		if err != nil {
			return nil, err
		}
		ints = append(ints, intVal)
	}
	sort.Slice(ints, func(i, j int) bool {
		return ints[i] < ints[j]
	})
	return ints, nil
}

func (f *FileIngester) intializeChunks(ctx context.Context, job *entities.TypedJob, fileSizeBytes int) []*chunk {
	var chunksIndices []int
	if job.DetailedStatus == nil {
		detailedStatus := &entities.StatusDetail{}
		job.DetailedStatus = detailedStatus
	}
	locationMap := make(map[string]map[string]string)
	job.DetailedStatus.LocationMap = locationMap
	numberOfChunks := fileSizeBytes / f.maxChunkBytes
	overflow := fileSizeBytes % f.maxChunkBytes
	if overflow > 0 {
		numberOfChunks++
	}
	locationMap[job_control.LocationS3Ingest] = make(map[string]string)
	locationMap[job_control.LocationS3Ingest][job_control.LocationS3IngestChunksCount] = strconv.Itoa(numberOfChunks)

	for i := 0; i < numberOfChunks; i++ {
		chunksIndices = append(chunksIndices, i+1)
	}

	return f.buildChunksFromIndices(chunksIndices, fileSizeBytes)
}

// Chunk indices start from 1 - 1st chunk, 2nd chunk etc (their position), unlike array indices.!!
func (f *FileIngester) buildChunksFromIndices(chunkIndices []int, fileSizeBytes int) []*chunk {
	var chunks []*chunk
	for _, i := range chunkIndices {
		chunk := &chunk{startByte: (f.maxChunkBytes * (i - 1)) + 1, endByte: f.maxChunkBytes * i, position: i, done: false}
		if i == 1 {
			chunk.startByte = f.fileBytesStartPosition
		}
		currentMaxByte := f.maxChunkBytes * i
		chunks = append(chunks, chunk)
		if currentMaxByte > fileSizeBytes {
			chunk.endByte = fileSizeBytes
			break
		}
	}
	return chunks
}
