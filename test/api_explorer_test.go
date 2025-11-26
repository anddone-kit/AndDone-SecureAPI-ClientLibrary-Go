package openapi

import (
	"context"
	"encoding/json"

	"fmt"
	// "io/ioutil"
	// "os"
	"testing"

	openapiclient "github.com/FMK-Agency/anddone-go-sdk-openapi-codegen"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_api_explorer(t *testing.T) {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)

	data := `{
		"type": "OpenPayment",
		"id": "c5ffedc0-d42e-439e-9efa-526528937e98"
	}`

	var requestBody openapiclient.SecurePaymentDetailsRequest
	json.Unmarshal([]byte(data), &requestBody)

	ctx := apiClient.SecurePaymentsAPI.SecurePaymentsdetailsPost(context.Background())
	ctx = ctx.XApiKey("T3Hj93GzbuhMLiNQg/yJ/yNArhFJeEHoSLyFZ9IBQkY=")
	ctx = ctx.XAppKey("bdYqRMdn")
	ctx = ctx.XVersion(2.3)
	ctx = ctx.Origin("136.34.79.196/32")
	ctx = ctx.SecurePaymentDetailsRequest(requestBody)

	resp, httpRes, err := apiClient.SecurePaymentsAPI.SecurePaymentsdetailsPostExecute(ctx)

	fmt.Print('\n')
	fmt.Print(resp)
	fmt.Print('\n')
	fmt.Print(httpRes)
	fmt.Print('\n')
	fmt.Print(err)
	fmt.Print('\n')

	require.Nil(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, 200, httpRes.StatusCode)
}

//
// 	ctx = ctx.XApiKey("T3Hj93GzbuhMLiNQg/yJ/yNArhFJeEHoSLyFZ9IBQkY=")
// 	ctx = ctx.XAppKey("bdYqRMdn")
// 	ctx = ctx.XVersion(2.3)
// 	ctx = ctx.Origin("73.164.237.28")
