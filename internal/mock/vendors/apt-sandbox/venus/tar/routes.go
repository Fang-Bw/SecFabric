package mockvendor

var routes = map[string]bool{
	"GET /tar/user/info":                   true,
	"GET /tar/user/logout":                 true,
	"POST /tar/asset/getAssetById":         true,
	"POST /tar/asset/page":                 true,
	"POST /tar/dashboard/overview":         true,
	"POST /tar/dashboard/statistics/total": true,
	"POST /tar/echo":                       true,
	"POST /tar/eventLog/detailPage":        true,
	"POST /tar/pcap/detail":                true,
	"POST /tar/pcap/trackFlow":             true,
	"POST /tar/user/login":                 true,
}
