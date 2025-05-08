# \SecureEmbeddedPremiumFinanceAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SecureEpfMerchantsQuotesPolicyPut**](SecureEmbeddedPremiumFinanceAPI.md#SecureEpfMerchantsQuotesPolicyPut) | **Put** /secure/epf/merchants/quotes/policy | This API is will update the policy number
[**SecureEpfQuotesBookingPut**](SecureEmbeddedPremiumFinanceAPI.md#SecureEpfQuotesBookingPut) | **Put** /secure/epf/quotes/booking | This API will update PFA to book a quote.
[**SecureEpfQuotesCaptureesignPut**](SecureEmbeddedPremiumFinanceAPI.md#SecureEpfQuotesCaptureesignPut) | **Put** /secure/epf/quotes/captureesign | This API will eSign the pfa with insured name.
[**SecureEpfQuotesGeneratePost**](SecureEmbeddedPremiumFinanceAPI.md#SecureEpfQuotesGeneratePost) | **Post** /secure/epf/quotes/generate | This API is used to Generate Quotes
[**SecureEpfQuotesIntentPost**](SecureEmbeddedPremiumFinanceAPI.md#SecureEpfQuotesIntentPost) | **Post** /secure/epf/quotes/intent | This API will return quotes created againsts a payment intent.
[**SecureEpfQuotesPost**](SecureEmbeddedPremiumFinanceAPI.md#SecureEpfQuotesPost) | **Post** /secure/epf/quotes | This API will return quote by QuoteKey.
[**SecureEpfRetrievepfaPost**](SecureEmbeddedPremiumFinanceAPI.md#SecureEpfRetrievepfaPost) | **Post** /secure/epf/retrievepfa | This API will return PFA for given quoteKey.



## SecureEpfMerchantsQuotesPolicyPut

> PFPolicyUpdateResponse SecureEpfMerchantsQuotesPolicyPut(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFPolicyUpdateRequestDTO(pFPolicyUpdateRequestDTO).Execute()

This API is will update the policy number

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
	pFPolicyUpdateRequestDTO := *openapiclient.NewPFPolicyUpdateRequestDTO(int32(123), float32(123), "Category_example", "NewPolicyNumber_example") // PFPolicyUpdateRequestDTO | Signature Request details (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureEmbeddedPremiumFinanceAPI.SecureEpfMerchantsQuotesPolicyPut(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFPolicyUpdateRequestDTO(pFPolicyUpdateRequestDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureEmbeddedPremiumFinanceAPI.SecureEpfMerchantsQuotesPolicyPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureEpfMerchantsQuotesPolicyPut`: PFPolicyUpdateResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureEmbeddedPremiumFinanceAPI.SecureEpfMerchantsQuotesPolicyPut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureEpfMerchantsQuotesPolicyPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **pFPolicyUpdateRequestDTO** | [**PFPolicyUpdateRequestDTO**](PFPolicyUpdateRequestDTO.md) | Signature Request details | 

### Return type

[**PFPolicyUpdateResponse**](PFPolicyUpdateResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureEpfQuotesBookingPut

> PFUpdatePFAResponse SecureEpfQuotesBookingPut(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFQuoteBookingRequest(pFQuoteBookingRequest).Execute()

This API will update PFA to book a quote.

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
	resp, r, err := apiClient.SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesBookingPut(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFQuoteBookingRequest(pFQuoteBookingRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesBookingPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureEpfQuotesBookingPut`: PFUpdatePFAResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesBookingPut`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureEpfQuotesBookingPutRequest struct via the builder pattern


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


## SecureEpfQuotesCaptureesignPut

> SecureEpfQuotesCaptureesignPut(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFQuoteEsignRequest(pFQuoteEsignRequest).Execute()

This API will eSign the pfa with insured name.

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
	pFQuoteEsignRequest := *openapiclient.NewPFQuoteEsignRequest("QuoteKey_example", "InsuredName_example") // PFQuoteEsignRequest | PFQuote Request (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesCaptureesignPut(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFQuoteEsignRequest(pFQuoteEsignRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesCaptureesignPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureEpfQuotesCaptureesignPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **pFQuoteEsignRequest** | [**PFQuoteEsignRequest**](PFQuoteEsignRequest.md) | PFQuote Request | 

### Return type

 (empty response body)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureEpfQuotesGeneratePost

> []PFGenerateQuoteResponse SecureEpfQuotesGeneratePost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).QuoteRequest(quoteRequest).Execute()

This API is used to Generate Quotes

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
	quoteRequest := *openapiclient.NewQuoteRequest("PaymentIntentId_example", *openapiclient.NewQuoteRequestDetails(), *openapiclient.NewQuoteRequestInsured("Email_example", *openapiclient.NewQuoteRequestInsuredAddress("Name_example", "Address1_example", "City_example", "State_example", "Zip_example")), *openapiclient.NewQuoteRequestAgent(), []openapiclient.QuoteRequestPoliciesInner{*openapiclient.NewQuoteRequestPoliciesInner(float32(123), "Coverage_example", "EffectiveDate_example", *openapiclient.NewQuoteRequestPoliciesInnerCompany("Name_example", "UniqueId_example"))}) // QuoteRequest | Quote Request (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesGeneratePost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).QuoteRequest(quoteRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesGeneratePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureEpfQuotesGeneratePost`: []PFGenerateQuoteResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesGeneratePost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureEpfQuotesGeneratePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **quoteRequest** | [**QuoteRequest**](QuoteRequest.md) | Quote Request | 

### Return type

[**[]PFGenerateQuoteResponse**](PFGenerateQuoteResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureEpfQuotesIntentPost

> []QuoteResponse SecureEpfQuotesIntentPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).GetQuoteRequest(getQuoteRequest).Execute()

This API will return quotes created againsts a payment intent.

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
	getQuoteRequest := *openapiclient.NewGetQuoteRequest("PaymentIntentId_example") // GetQuoteRequest | Signature Request details (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesIntentPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).GetQuoteRequest(getQuoteRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesIntentPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureEpfQuotesIntentPost`: []QuoteResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesIntentPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureEpfQuotesIntentPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **getQuoteRequest** | [**GetQuoteRequest**](GetQuoteRequest.md) | Signature Request details | 

### Return type

[**[]QuoteResponse**](QuoteResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureEpfQuotesPost

> QuoteResponse SecureEpfQuotesPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).GetQuoteKeyRequest(getQuoteKeyRequest).Execute()

This API will return quote by QuoteKey.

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
	getQuoteKeyRequest := *openapiclient.NewGetQuoteKeyRequest("QuoteKey_example") // GetQuoteKeyRequest | Signature Request details (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).GetQuoteKeyRequest(getQuoteKeyRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureEpfQuotesPost`: QuoteResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureEmbeddedPremiumFinanceAPI.SecureEpfQuotesPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureEpfQuotesPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **getQuoteKeyRequest** | [**GetQuoteKeyRequest**](GetQuoteKeyRequest.md) | Signature Request details | 

### Return type

[**QuoteResponse**](QuoteResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureEpfRetrievepfaPost

> string SecureEpfRetrievepfaPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFRetrievePFARequestDTO(pFRetrievePFARequestDTO).Execute()

This API will return PFA for given quoteKey.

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
	pFRetrievePFARequestDTO := *openapiclient.NewPFRetrievePFARequestDTO("QuoteKey_example") // PFRetrievePFARequestDTO | PFRetrieve PFA Request (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureEmbeddedPremiumFinanceAPI.SecureEpfRetrievepfaPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PFRetrievePFARequestDTO(pFRetrievePFARequestDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureEmbeddedPremiumFinanceAPI.SecureEpfRetrievepfaPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureEpfRetrievepfaPost`: string
	fmt.Fprintf(os.Stdout, "Response from `SecureEmbeddedPremiumFinanceAPI.SecureEpfRetrievepfaPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureEpfRetrievepfaPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **pFRetrievePFARequestDTO** | [**PFRetrievePFARequestDTO**](PFRetrievePFARequestDTO.md) | PFRetrieve PFA Request | 

### Return type

**string**

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

