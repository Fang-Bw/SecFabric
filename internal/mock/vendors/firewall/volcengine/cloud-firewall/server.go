package mockvendor

import (
	waf "github.com/JimWen/secfabric/internal/mock/vendors/waf/volcengine/waf"
	"net/http"
	"strings"
)

func New(_ int64, credential string) http.Handler {
	return waf.Signed("fw_center", "2021-09-06", credential, strings.Fields("DescribeAddressBook DescribeControlPolicy DescribeControlPolicyByRuleId DescribeControlPolicyPriorUsed DescribeVpcFirewallList DescribeVpcFirewallAclRuleList DescribeVpcFirewallAclRulePriorUsed DescribeNatFirewallList DescribeNatFirewallControlPolicy DescribeNatFirewallControlPolicyPriorityUsed DescribeDnsControlPolicy DescribeVpcs DescribeAclBackup GetPolicyAnalyzeOverview GetPolicyAnalyzeResult GetPolicyAnalyzeDetail GetPolicyCheckResult QueryUserAlarmConfig DescribeTransitRouterResourcesList DescribeVpcFirewallRoutePolicyList AssetList"))
}
