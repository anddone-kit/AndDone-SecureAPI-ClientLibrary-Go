# \SecurePaymentLinksAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SecurePaymentlinksDetailsPost**](SecurePaymentLinksAPI.md#SecurePaymentlinksDetailsPost) | **Post** /secure/paymentlinks/details | This API is used for getting Payment Links by PaymentLink ID
[**SecurePaymentlinksExpirationsPost**](SecurePaymentLinksAPI.md#SecurePaymentlinksExpirationsPost) | **Post** /secure/paymentlinks/expirations | This API is used for to set expired payment link
[**SecurePaymentlinksIdPut**](SecurePaymentLinksAPI.md#SecurePaymentlinksIdPut) | **Put** /secure/paymentlinks/{id} | This API is used to update Payment Links
[**SecurePaymentlinksPost**](SecurePaymentLinksAPI.md#SecurePaymentlinksPost) | **Post** /secure/paymentlinks | This API is used to create Payment Links



## SecurePaymentlinksDetailsPost

> PaymentLinkResponse SecurePaymentlinksDetailsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecurePaymentLinkRequest(securePaymentLinkRequest).Execute()

This API is used for getting Payment Links by PaymentLink ID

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
	securePaymentLinkRequest := *openapiclient.NewSecurePaymentLinkRequest("PaymentLinkId_example") // SecurePaymentLinkRequest | Secure Payment Link Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentLinksAPI.SecurePaymentlinksDetailsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecurePaymentLinkRequest(securePaymentLinkRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentLinksAPI.SecurePaymentlinksDetailsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecurePaymentlinksDetailsPost`: PaymentLinkResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentLinksAPI.SecurePaymentlinksDetailsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecurePaymentlinksDetailsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **securePaymentLinkRequest** | [**SecurePaymentLinkRequest**](SecurePaymentLinkRequest.md) | Secure Payment Link Request | 

### Return type

[**PaymentLinkResponse**](PaymentLinkResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecurePaymentlinksExpirationsPost

> PaymentLinkExpiresResponse SecurePaymentlinksExpirationsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecurePaymentLinkRequest(securePaymentLinkRequest).Execute()

This API is used for to set expired payment link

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
	securePaymentLinkRequest := *openapiclient.NewSecurePaymentLinkRequest("PaymentLinkId_example") // SecurePaymentLinkRequest | Secure Payment Link Request (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentLinksAPI.SecurePaymentlinksExpirationsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecurePaymentLinkRequest(securePaymentLinkRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentLinksAPI.SecurePaymentlinksExpirationsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecurePaymentlinksExpirationsPost`: PaymentLinkExpiresResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentLinksAPI.SecurePaymentlinksExpirationsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecurePaymentlinksExpirationsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **securePaymentLinkRequest** | [**SecurePaymentLinkRequest**](SecurePaymentLinkRequest.md) | Secure Payment Link Request | 

### Return type

[**PaymentLinkExpiresResponse**](PaymentLinkExpiresResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecurePaymentlinksIdPut

> PaymentLinkResponse SecurePaymentlinksIdPut(ctx, id).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureUpdatePaymentLinkRequest(secureUpdatePaymentLinkRequest).Execute()

This API is used to update Payment Links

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
	id := "id_example" // string | PaymentLink identifier
	secureUpdatePaymentLinkRequest := *openapiclient.NewSecureUpdatePaymentLinkRequest() // SecureUpdatePaymentLinkRequest | Payment Link Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentLinksAPI.SecurePaymentlinksIdPut(context.Background(), id).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureUpdatePaymentLinkRequest(secureUpdatePaymentLinkRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentLinksAPI.SecurePaymentlinksIdPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecurePaymentlinksIdPut`: PaymentLinkResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentLinksAPI.SecurePaymentlinksIdPut`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | PaymentLink identifier | 

### Other Parameters

Other parameters are passed through a pointer to a apiSecurePaymentlinksIdPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 

 **secureUpdatePaymentLinkRequest** | [**SecureUpdatePaymentLinkRequest**](SecureUpdatePaymentLinkRequest.md) | Payment Link Request | 

### Return type

[**PaymentLinkResponse**](PaymentLinkResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecurePaymentlinksPost

> PaymentLinkResponse SecurePaymentlinksPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentLinkRequest(paymentLinkRequest).Execute()

This API is used to create Payment Links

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
	paymentLinkRequest := *openapiclient.NewPaymentLinkRequest("MerchantId_example", "Title_example", float32(123), int32(123), "ExpireInUnit_example", *openapiclient.NewPaymentLinkRequestSettings(*openapiclient.NewPaymentLinkRequestSettingsIntent([]string{"PaymentTypes_example"})), []openapiclient.PaymentLinkResponseReferenceDataListInner{*openapiclient.NewPaymentLinkResponseReferenceDataListInner()}) // PaymentLinkRequest | Payment Link Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentLinksAPI.SecurePaymentlinksPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentLinkRequest(paymentLinkRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentLinksAPI.SecurePaymentlinksPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecurePaymentlinksPost`: PaymentLinkResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentLinksAPI.SecurePaymentlinksPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecurePaymentlinksPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **paymentLinkRequest** | [**PaymentLinkRequest**](PaymentLinkRequest.md) | Payment Link Request | 

### Return type

[**PaymentLinkResponse**](PaymentLinkResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

