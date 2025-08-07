package utils

import (
	"fmt"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/entities"
)

// BuildPagination builds the pagination and gives the startAt and endAt for the current request.
func BuildPagination(pageNumber, pageSize, lengthOfRecords int, urlContext, baseLink string) (int, int, entities.Pagination) {
	if lengthOfRecords < 1 {
		return 0, 0, entities.Pagination{}
	}

	linkTemplate := urlContext + baseLink + "?page_size=%d&page_number=%d"
	pageStartAt := (pageNumber - 1) * pageSize
	pageEndAt := pageNumber * pageSize
	if pageStartAt > lengthOfRecords {
		pageStartAt = 0
	}
	log.Infof("1: pageStartAt: %d,  pageEndAt: %d", pageStartAt, pageEndAt)
	pageEndAt = MinInt(pageEndAt, lengthOfRecords)
	log.Infof("2: pageStartAt: %d,  pageEndAt: %d", pageStartAt, pageEndAt)
	pagination := entities.Pagination{}
	pagination.TotalCount = lengthOfRecords
	pagination.Links.First = fmt.Sprintf(linkTemplate, pageSize, 1)
	pagination.Links.Last = fmt.Sprintf(linkTemplate, pageSize,
		lengthOfRecords/pageSize+MinInt(1, lengthOfRecords%pageSize))
	if pageStartAt > 0 {
		pagination.Links.Previous = fmt.Sprintf(linkTemplate, pageSize, pageNumber-1)
	}
	if pageEndAt < lengthOfRecords {
		pagination.Links.Next = fmt.Sprintf(linkTemplate, pageSize, pageNumber+1)
	}
	return pageStartAt, pageEndAt, pagination
}
