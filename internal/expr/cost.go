package expr

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/checker"
	"github.com/google/cel-go/common/ast"
	"github.com/google/cel-go/common/types/ref"
)

// Charge the bounded worst case, including PEM parsing, for every RSA call.
// Compared with CEL's default cost of one for custom functions, this keeps
// repeated public-key operations from exhausting CPU within the deterministic cost budget.
const rsaOperationCost uint64 = 100_000

type cryptoCostEstimator struct{}

func (cryptoCostEstimator) EstimateSize(checker.AstNode) *checker.SizeEstimate { return nil }

func (cryptoCostEstimator) EstimateCallCost(_ string, overload string, _ *checker.AstNode, _ []checker.AstNode) *checker.CallEstimate {
	cost := cryptoCost(overload)
	if cost == 0 {
		return nil
	}
	return &checker.CallEstimate{
		CostEstimate: checker.CostEstimate{Min: cost, Max: cost},
		ResultSize:   cryptoResultSize(overload),
	}
}

func (cryptoCostEstimator) CallCost(_ string, overload string, _ []ref.Val, _ ref.Val) *uint64 {
	cost := cryptoCost(overload)
	if cost == 0 {
		return nil
	}
	return &cost
}

func validateCryptoCost(env *cel.Env, tree *cel.Ast, limit uint64) error {
	hasCrypto := false
	ast.PreOrderVisit(tree.NativeRep().Expr(), ast.NewExprVisitor(func(node ast.Expr) {
		if node.Kind() == ast.CallKind && cryptoCost("sf_"+node.AsCall().FunctionName()) > 0 {
			hasCrypto = true
		}
	}))
	if !hasCrypto {
		return nil
	}
	estimate, err := env.EstimateCost(tree, cryptoCostEstimator{})
	if err != nil {
		return fmt.Errorf("cryptographic expression cost estimation failed")
	}
	if estimate.Min > limit {
		return fmt.Errorf("SF_EXPR_LIMIT: cryptographic expression exceeds static cost budget")
	}
	return nil
}

func rsaFunction(overload string) bool {
	return overload == "sf_rsaOAEPEncryptBase64" || overload == "sf_rsaPKCS1v15EncryptBase64"
}

// AES is limited to 64 KiB of plaintext. Charge its bounded worst case for
// every call, even when plaintext is short, to bound dynamic comprehensions.
func cryptoCost(overload string) uint64 {
	if rsaFunction(overload) {
		return rsaOperationCost
	}
	switch overload {
	case "sf_urlCanonicalPath", "sf_urlCanonicalQuery", "urlCanonicalPath_string", "urlCanonicalQuery_string":
		return 10_000
	case "sf_aesCBCEncryptHex", "sf_aesCBCEncryptBase64", "sf_aesCBCEncryptHex_padding", "sf_aesCBCEncryptBase64_padding":
		return 10_000
	}
	return 0
}

func cryptoResultSize(overload string) *checker.SizeEstimate {
	if strings.Contains(overload, "urlCanonical") {
		return &checker.SizeEstimate{Min: 0, Max: 3*65536 + 1}
	}
	if rsaFunction(overload) {
		return &checker.SizeEstimate{Min: 344, Max: 1368}
	}
	maxBytes := maxAESPlaintextBytes + 16
	maxEncoded := maxBytes * 2
	if strings.Contains(overload, "Base64") {
		maxEncoded = base64.StdEncoding.EncodedLen(maxBytes)
	}
	return &checker.SizeEstimate{Min: 0, Max: uint64(maxEncoded)}
}
