# \SecurePaymentIntentAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SecurePaymentintentsExpirationsPost**](SecurePaymentIntentAPI.md#SecurePaymentintentsExpirationsPost) | **Post** /secure/paymentintents/expirations | This API expires the payment Intent or link.
[**SecurePaymentintentsPost**](SecurePaymentIntentAPI.md#SecurePaymentintentsPost) | **Post** /secure/paymentintents | This API is use to create Secure payment Intent.



## SecurePaymentintentsExpirationsPost

> PaymentIntentExpiresResponse SecurePaymentintentsExpirationsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).Id(id).Execute()

This API expires the payment Intent or link.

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
	id := "id_example" // string | Payment Intent Id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentIntentAPI.SecurePaymentintentsExpirationsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).Id(id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentIntentAPI.SecurePaymentintentsExpirationsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecurePaymentintentsExpirationsPost`: PaymentIntentExpiresResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentIntentAPI.SecurePaymentintentsExpirationsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecurePaymentintentsExpirationsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **id** | **string** | Payment Intent Id | 

### Return type

[**PaymentIntentExpiresResponse**](PaymentIntentExpiresResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecurePaymentintentsPost

> PaymentIntentResponse SecurePaymentintentsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentIntentRequest(paymentIntentRequest).Execute()

This API is use to create Secure payment Intent.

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
	paymentIntentRequest := *openapiclient.NewPaymentIntentRequest("Title_example", float32(123), *openapiclient.NewPaymentIntentRequestIntent(), "AdditionalDetailsPreference_example") // PaymentIntentRequest | Payment Intent Request (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentIntentAPI.SecurePaymentintentsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentIntentRequest(paymentIntentRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentIntentAPI.SecurePaymentintentsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecurePaymentintentsPost`: PaymentIntentResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentIntentAPI.SecurePaymentintentsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecurePaymentintentsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **paymentIntentRequest** | [**PaymentIntentRequest**](PaymentIntentRequest.md) | Payment Intent Request | 

### Return type

[**PaymentIntentResponse**](PaymentIntentResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

