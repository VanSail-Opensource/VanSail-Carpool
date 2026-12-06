package xnode

import (
	"net/http"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

// HourlyTrafficHistoryRepository is implemented only after accepted hourly
// samples and dropped-coverage evidence share the native journal's atomic
// persistence and replay deduplication. It must be a memory-only readiness check.
type HourlyTrafficHistoryRepository interface {
	HourlyTrafficHistoryReady() bool
}

func (m *Master) hourlyTrafficHistoryReady() bool {
	repo, ok := m.service.repo.(HourlyTrafficHistoryRepository)
	return ok && repo.HourlyTrafficHistoryReady()
}

// hourlyAccountingOffer keeps receipt compatibility for draining legacy mixed
// journals whenever boot-scoped traffic streams are negotiated.
func (m *Master) hourlyAccountingOffer(request *http.Request, response http.Header) {
	if !m.hourlyTrafficHistoryReady() {
		return
	}
	if _, supported := m.service.repo.(TrafficStreamRepository); !supported || request.Header.Get(wire.TrafficStreamHeader) != wire.TrafficStreamFormat {
		return
	}
	response.Set(wire.HourlyAccountingHeader, wire.HourlyAccountingFormat)
}
