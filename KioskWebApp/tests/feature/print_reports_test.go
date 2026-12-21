package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/httpclienttest"

	"app/tests"
)

const printReportPath = "/api/photo-sessions/" + sessionID + "/print"

func TestTheBoothRelaysAPrintToTheServer(t *testing.T) {
	client := connected(t)
	server := httpclienttest.New(client).
		Respond("server.test/api/v1/photo-sessions/*/print", httpclienttest.JSON(map[string]string{}).WithStatus(http.StatusNoContent)).
		PreventStrayRequests()

	client.PostJSON(printReportPath, nil).AssertNoContent()

	server.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost &&
			req.URL == "https://server.test/api/v1/photo-sessions/"+sessionID+"/print" &&
			req.HasHeader("Authorization", "Bearer kiosk-secret")
	})
	server.AssertSentCount(1)
}

func TestAFailedPrintRelayAnswers503(t *testing.T) {
	client := connected(t)
	httpclienttest.New(client).
		Respond("server.test/api/v1/photo-sessions/*/print", httpclienttest.JSON(map[string]string{"message": "down"}).WithStatus(http.StatusInternalServerError)).
		PreventStrayRequests()

	client.PostJSON(printReportPath, nil).AssertStatus(http.StatusServiceUnavailable)
}

func TestAPrintRelayWithoutAServerAnswers503(t *testing.T) {
	client := tests.New(t)

	client.PostJSON(printReportPath, nil).AssertStatus(http.StatusServiceUnavailable)
}

func TestAPrintRelayRefusesAnInvalidSessionID(t *testing.T) {
	client := connected(t)

	client.PostJSON("/api/photo-sessions/not-a-uuid/print", nil).AssertNotFound()
}

func TestARefusedPrintReportTellsTheBoothToStopRetrying(t *testing.T) {
	for _, upstream := range []int{http.StatusForbidden, http.StatusNotFound, http.StatusConflict} {
		t.Run(http.StatusText(upstream), func(t *testing.T) {
			client := connected(t)
			httpclienttest.New(client).
				Respond("server.test/api/v1/photo-sessions/*/print", httpclienttest.JSON(map[string]string{"message": "no"}).WithStatus(upstream)).
				PreventStrayRequests()

			client.PostJSON(printReportPath, nil).AssertStatus(http.StatusUnprocessableEntity)
		})
	}
}

func TestABusyServerKeepsThePrintReportQueued(t *testing.T) {
	client := connected(t)
	httpclienttest.New(client).
		Respond("server.test/api/v1/photo-sessions/*/print", httpclienttest.JSON(map[string]string{"message": "slow down"}).WithStatus(http.StatusTooManyRequests)).
		PreventStrayRequests()

	client.PostJSON(printReportPath, nil).AssertStatus(http.StatusServiceUnavailable)
}
