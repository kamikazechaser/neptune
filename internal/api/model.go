package api

type (
	OKResponse struct {
		Ok          bool           `json:"ok"`
		Description string         `json:"description"`
		Result      map[string]any `json:"result"`
	}

	ErrResponse struct {
		Ok          bool   `json:"ok"`
		Description string `json:"description"`
	}

	ValidatorReportData struct {
		Name             string  `json:"name"`
		Address          string  `json:"address"`
		RPCURL           string  `json:"rpcUrl"`
		UptimePercentage float64 `json:"uptimePercentage"`
	}
)
