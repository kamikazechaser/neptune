package chain

import (
	"net/http"
	"time"

	"github.com/failsafe-go/failsafe-go/failsafehttp"
)

var retryPolicy = failsafehttp.NewRetryPolicyBuilder().WithDelay(time.Second).WithMaxAttempts(3).Build()

func failsafeHTTPTransport() http.RoundTripper {
	return failsafehttp.NewRoundTripper(nil, retryPolicy)
}
