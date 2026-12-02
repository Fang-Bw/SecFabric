package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR19HuaweiOfficialSignatureRecomputation(t *testing.T) {
	r := RecordedRequest{Method: "GET", Path: "/v3/zones", Host: "example.invalid", Headers: map[string][]string{"content-type": {"application/json"}, "x-sdk-date": {"20261018T030405Z"}}, Query: map[string][]string{"q": {"a b+c"}}}
	canonical := "GET\n/v3/zones/\nq=a%20b%2Bc\ncontent-type:application/json\nhost:example.invalid\nx-sdk-date:20261018T030405Z\n\ncontent-type;host;x-sdk-date\n" + digestSHA256("")
	signature := hmacHex("fake-r19-sk", "SDK-HMAC-SHA256\n20261018T030405Z\n"+digestSHA256(canonical))
	r.Headers["authorization"] = []string{"SDK-HMAC-SHA256 Access=fake-r19-ak, SignedHeaders=content-type;host;x-sdk-date, Signature=" + signature}
	_, err := verifySignature("huawei-sdk-hmac-sha256", r, map[string]any{"ak": "fake-r19-ak", "sk": "fake-r19-sk"})
	require.NoError(t, err)
	r.Path = "/v3/different"
	_, err = verifySignature("huawei-sdk-hmac-sha256", r, map[string]any{"ak": "fake-r19-ak", "sk": "fake-r19-sk"})
	require.Error(t, err, "the signed path must still be authenticated")
}
