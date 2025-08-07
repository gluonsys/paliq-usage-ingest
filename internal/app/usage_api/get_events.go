package usage_api

import (
	"encoding/json"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strconv"
	"strings"
	"time"
)

const (
	querySelectMeters = `
	SELECT time, event_id, external_customer_id, attributes
	FROM usages 
	WHERE time <= $1 and 
	company_id = $2 and
	meter_group = $3 and 
	COALESCE (meter_key, meter_group, meter_key) = $4
	ORDER BY time desc
	LIMIT 100`
)

type EventResponse map[string]interface{}

type EventsResponse struct {
	Status bool             `json:"status"`
	Data   []*EventResponse `json:"data"`
}

func (uh *UsageHandler) getEvents(writer http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Error("Error getting user id  or company id from the request..")
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	q := request.URL.Query()
	meterGroup := q.Get(meterGroupParam)
	meterKey := q.Get(meterKeyParam)
	fromString := q.Get(fromParam)

	log.Debugf("got [meterGroup, meterKey, from] params [%s, %s, %s]", meterGroup, meterKeyParam, fromString)
	if strings.TrimSpace(meterGroup) == "" {
		log.Errorf("Missing meter group")
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(meterKey) == "" {
		log.Errorf("Missing meter key")
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	fromInt, err := strconv.ParseInt(fromString, 10, 64)
	if err != nil {
		log.Errorf("Bad from: %s error: %v", fromString, err)
		writer.WriteHeader(http.StatusBadRequest)
	}

	fromTime := time.Unix(fromInt, 0)
	eventRows, err := uh.tsdbClient.Query(ctx, querySelectMeters, fromTime, companyID, meterGroup, meterKey)

	if err != nil {
		log.Errorf("Query error: %v", err)
		writer.WriteHeader(http.StatusBadRequest)
	}

	var events []*EventResponse
	response := EventsResponse{
		Status: false,
		Data:   events,
	}
	for eventRows.Next() {
		var event EventResponse
		columns, err := eventRows.Values()
		if err != nil {
			continue
		}
		//	SELECT time, event_id, external_customer_id, attributes

		event["time"] = columns[0].(time.Time)
		event["event_id"] = columns[1].(string)
		event["account_id"] = columns[2].(string)

		attributeMap := columns[3].(map[string]interface{})
		_, mt := attributeMap[metricTypeAttributeKey]
		_, mv := attributeMap[metricValueKey]
		_, te := attributeMap[metricTemporalityKey]
		otlp := mt && mv && te
		for attribute, value := range attributeMap {
			if otlp && (attribute == metricTypeAttributeKey || attribute == metricTemporalityKey) {
				continue
			}
			if !otlp && (attribute == utils.FileMaxTimeStamp || attribute == utils.FileMinTimeStamp) {
				continue
			}
			event[attribute] = value
		}
		events = append(events, &event)
	}

	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	apiResponse := entities.ApiResponse{}
	apiResponse.Result = response
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode events response %v", err)
		writer.WriteHeader(http.StatusInternalServerError)
	}
}
