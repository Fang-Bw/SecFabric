package catalog

// Historical package identities from R15 layer removal and S1 renames/merges.
// Keep explicit names: deriving them from future paths or source references
// would silently change upgrade eligibility for installed packages.
var predecessorNames = map[string][]string{
	"chaitin-safeline-v1-0-0":           {"chaitin-safeline-waf-v1-0-0", "chaitin-safeline-waf"},
	"qianxin-ngsoc-v4-15-1":             {"ngsoc-v4-15-1"},
	"qianxin-skyeye-v4-0-14-0-sp2":      {"skyeye-v4-0-14-0-sp2"},
	"sangfor-af-v8-0-85":                {"sangfor-af"},
	"sangfor-edr":                       {"sangfor-edr-webcli"},
	"sangfor-xdr-apps-api":              {"sangfor-xdr"},
	"sangfor-sip":                       {"sangfor-sip-v92"},
	"threatbook-onesec-v2-8-2":          {"onesec-v2-8-2"},
	"threatbook-tdp-v3-3-10":            {"tdp-v3-3-10"},
	"qihoo360-firewall-v5-5":            {"360-fw-v5-5"},
	"qihoo360-waf-v5-5":                 {"360-waf-v5-5"},
	"chaitin-muyun-v3":                  {"chaitin-muyun-api-v3"},
	"huaweicloud-waf":                   {"huaweicloud-waf-v39"},
	"qianxin-secgate3600-v3-6-6-0":      {"secgate3600-v3-6-6-0", "qianxin-secgate3600-address", "qianxin-secgate3600-policy"},
	"qianxin-secgate3600-web":           {"qianxin-secgate3600-http-x"},
	"threatbook-onesig-v2-5-3-20250710": {"onesig-v2-5-3-d20250710"},
	"threatbook-onesig-v2-5-3-20260321": {"onesig-v2-5-3-d20260321"},
	"threatbook-tdp":                    {"threatbook-tdp-host"},
}
