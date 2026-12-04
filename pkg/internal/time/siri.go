package time

import "time"

type SiriTime struct {
	time.Time
}

func (t *SiriTime) UnmarshalJSON(data []byte) error {
	if string(data) == `""` || string(data) == "null" {
		t.Time = time.Time{}
		return nil
	}
	return t.Time.UnmarshalJSON(data)
}

type Siri struct {
	ServiceDelivery ServiceDelivery `json:"ServiceDelivery"`
}

type ServiceDelivery struct {
	ResponseTimestamp         SiriTime                 `json:"ResponseTimestamp"`
	ProducerRef               string                   `json:"ProducerRef"`
	ResponseMessageIdentifier string                   `json:"ResponseMessageIdentifier"`
	StopMonitoringDelivery    []StopMonitoringDelivery `json:"StopMonitoringDelivery"`
}

type StopMonitoringDelivery struct {
	ResponseTimestamp  SiriTime             `json:"ResponseTimestamp"`
	Version            string               `json:"Version"`
	Status             string               `json:"Status"`
	MonitoredStopVisit []MonitoredStopVisit `json:"MonitoredStopVisit"`
	StopLineNotice     []interface{}        `json:"StopLineNotice"`
	ServiceException   []interface{}        `json:"ServiceException"`
}

type MonitoredStopVisit struct {
	RecordedAtTime          SiriTime                `json:"RecordedAtTime"`
	ItemIdentifier          string                  `json:"ItemIdentifier"`
	MonitoringRef           ValueWrapper            `json:"MonitoringRef"`
	MonitoredVehicleJourney MonitoredVehicleJourney `json:"MonitoredVehicleJourney"`
}

type MonitoredVehicleJourney struct {
	LineRef                 ValueWrapper            `json:"LineRef"`
	OperatorRef             map[string]interface{}  `json:"OperatorRef"`
	FramedVehicleJourneyRef FramedVehicleJourneyRef `json:"FramedVehicleJourneyRef"`
	DirectionName           []ValueWrapper          `json:"DirectionName"`
	DestinationRef          ValueWrapper            `json:"DestinationRef"`
	DestinationName         []ValueWrapper          `json:"DestinationName"`
	VehicleJourneyName      []ValueWrapper          `json:"VehicleJourneyName"`
	JourneyNote             []ValueWrapper          `json:"JourneyNote"`
	MonitoredCall           MonitoredCall           `json:"MonitoredCall"`
	TrainNumbers            TrainNumbers            `json:"TrainNumbers"`
	VehicleFeatureRef       []string                `json:"VehicleFeatureRef"`
	DirectionRef            ValueWrapper            `json:"DirectionRef"`
}

type FramedVehicleJourneyRef struct {
	DataFrameRef           ValueWrapper `json:"DataFrameRef"`
	DatedVehicleJourneyRef string       `json:"DatedVehicleJourneyRef"`
}

type MonitoredCall struct {
	StopPointName           []ValueWrapper `json:"StopPointName"`
	VehicleAtStop           bool           `json:"VehicleAtStop"`
	DestinationDisplay      []ValueWrapper `json:"DestinationDisplay"`
	ArrivalStopAssignment   StopAssignment `json:"ArrivalStopAssignment"`
	DepartureStopAssignment StopAssignment `json:"DepartureStopAssignment"`
	ExpectedArrivalTime     SiriTime       `json:"ExpectedArrivalTime"`
	ExpectedDepartureTime   SiriTime       `json:"ExpectedDepartureTime"`
	DepartureStatus         string         `json:"DepartureStatus"`
	Order                   int            `json:"Order"`
	AimedArrivalTime        SiriTime       `json:"AimedArrivalTime"`
	ArrivalPlatformName     ValueWrapper   `json:"ArrivalPlatformName"`
	AimedDepartureTime      SiriTime       `json:"AimedDepartureTime"`
	ArrivalStatus           string         `json:"ArrivalStatus"`
}

type StopAssignment struct {
	ExpectedQuayRef ValueWrapper `json:"ExpectedQuayRef"`
}

type TrainNumbers struct {
	TrainNumberRef []ValueWrapper `json:"TrainNumberRef"`
}

type ValueWrapper struct {
	Value string `json:"value"`
}
