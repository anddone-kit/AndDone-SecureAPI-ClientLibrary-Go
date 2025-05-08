# \SecureEmbeddedPremiumFinanceEndorsementsAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SecureEpfEndorsementsPost**](SecureEmbeddedPremiumFinanceEndorsementsAPI.md#SecureEpfEndorsementsPost) | **Post** /secure/epf/endorsements | This API will do a check of eligibility of account
[**SecureEpfQuoteEndorsementBookingPut**](SecureEmbeddedPremiumFinanceEndorsementsAPI.md#SecureEpfQuoteEndorsementBookingPut) | **Put** /secure/epf/quote/endorsement/booking | This API will update PFA to book a endorsement quote.
[**SecureEpfQuoteEndorsementPost**](SecureEmbeddedPremiumFinanceEndorsementsAPI.md#SecureEpfQuoteEndorsementPost) | **Post** /secure/epf/quote/endorsement | This API will do return a quote for an existing policy or new policy for an existing account



## SecureEpfEndorsementsPost

> PFCheckEndorsementsResponse SecureEpfEndorsementsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFCheckEndorsementsRequest(pFCheckEndorsementsRequest).Execute()

This API will do a check of eligibility of account

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	pFCheckEndorsementsRequest := *openapiclient.NewPFCheckEndorsementsRequest("AccountNumber_example") // PFCheckEndorsementsRequest | PF Check Endorsement Request details

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureEmbeddedPremiumFinanceEndorsementsAPI.SecureEpfEndorsementsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFCheckEndorsementsRequest(pFCheckEndorsementsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureEmbeddedPremiumFinanceEndorsementsAPI.SecureEpfEndorsementsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureEpfEndorsementsPost`: PFCheckEndorsementsResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureEmbeddedPremiumFinanceEndorsementsAPI.SecureEpfEndorsementsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureEpfEndorsementsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **pFCheckEndorsementsRequest** | [**PFCheckEndorsementsRequest**](PFCheckEndorsementsRequest.md) | PF Check Endorsement Request details | 

### Return type

[**PFCheckEndorsementsResponse**](PFCheckEndorsementsResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureEpfQuoteEndorsementBookingPut

> PFUpdatePFAResponse SecureEpfQuoteEndorsementBookingPut(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFQuoteBookingRequest(pFQuoteBookingRequest).Execute()

This API will update PFA to book a endorsement quote.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	pFQuoteBookingRequest := *openapiclient.NewPFQuoteBookingRequest(int32(123)) // PFQuoteBookingRequest | PFQuoteBooking Request details

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureEmbeddedPremiumFinanceEndorsementsAPI.SecureEpfQuoteEndorsementBookingPut(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFQuoteBookingRequest(pFQuoteBookingRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureEmbeddedPremiumFinanceEndorsementsAPI.SecureEpfQuoteEndorsementBookingPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureEpfQuoteEndorsementBookingPut`: PFUpdatePFAResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureEmbeddedPremiumFinanceEndorsementsAPI.SecureEpfQuoteEndorsementBookingPut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureEpfQuoteEndorsementBookingPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **pFQuoteBookingRequest** | [**PFQuoteBookingRequest**](PFQuoteBookingRequest.md) | PFQuoteBooking Request details | 

### Return type

[**PFUpdatePFAResponse**](PFUpdatePFAResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureEpfQuoteEndorsementPost

> PFEndorsementResponse SecureEpfQuoteEndorsementPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFEndorsementRequest(pFEndorsementRequest).Execute()

This API will do return a quote for an existing policy or new policy for an existing account

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	pFEndorsementRequest := *openapiclient.NewPFEndorsementRequest(*openapiclient.NewPFEndorsementRequestQuote("AgreementId_example", "MerchantReference_example", []openapiclient.PFEndorsementRequestQuotePoliciesInner{*openapiclient.NewPFEndorsementRequestQuotePoliciesInner(float32(123), "EffectiveDate_example", "ExpirationDate_example")})) // PFEndorsementRequest | PF Endorsement Request details

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureEmbeddedPremiumFinanceEndorsementsAPI.SecureEpfQuoteEndorsementPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFEndorsementRequest(pFEndorsementRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureEmbeddedPremiumFinanceEndorsementsAPI.SecureEpfQuoteEndorsementPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureEpfQuoteEndorsementPost`: PFEndorsementResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureEmbeddedPremiumFinanceEndorsementsAPI.SecureEpfQuoteEndorsementPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureEpfQuoteEndorsementPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **pFEndorsementRequest** | [**PFEndorsementRequest**](PFEndorsementRequest.md) | PF Endorsement Request details | 

### Return type

[**PFEndorsementResponse**](PFEndorsementResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

