# \SecurePaymentBatchingAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SecureBatchesDetailsPost**](SecurePaymentBatchingAPI.md#SecureBatchesDetailsPost) | **Post** /secure/batches/details | This API is used for getting Secure Payment Batch Details
[**SecureBatchesExecutePost**](SecurePaymentBatchingAPI.md#SecureBatchesExecutePost) | **Post** /secure/batches/execute | This API execute on-demand batch transaction.
[**SecureBatchesPost**](SecurePaymentBatchingAPI.md#SecureBatchesPost) | **Post** /secure/batches | This API is used for getting Secure Payment Batches
[**SecureBatchesTimelinesPost**](SecurePaymentBatchingAPI.md#SecureBatchesTimelinesPost) | **Post** /secure/batches/timelines | This API will returns batch timeline.
[**SecureBatchesTransactionsCancelPost**](SecurePaymentBatchingAPI.md#SecureBatchesTransactionsCancelPost) | **Post** /secure/batches/transactions/cancel | This API cancels transactions from an active batch.



## SecureBatchesDetailsPost

> []PaymentBatchDetailsResponse SecureBatchesDetailsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecurePaymentBatchDetailsRequest(securePaymentBatchDetailsRequest).Execute()

This API is used for getting Secure Payment Batch Details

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
	securePaymentBatchDetailsRequest := *openapiclient.NewSecurePaymentBatchDetailsRequest("BatchId_example") // SecurePaymentBatchDetailsRequest | Secure Payment Batch Details Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentBatchingAPI.SecureBatchesDetailsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecurePaymentBatchDetailsRequest(securePaymentBatchDetailsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentBatchingAPI.SecureBatchesDetailsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureBatchesDetailsPost`: []PaymentBatchDetailsResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentBatchingAPI.SecureBatchesDetailsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureBatchesDetailsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **securePaymentBatchDetailsRequest** | [**SecurePaymentBatchDetailsRequest**](SecurePaymentBatchDetailsRequest.md) | Secure Payment Batch Details Request | 

### Return type

[**[]PaymentBatchDetailsResponse**](PaymentBatchDetailsResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureBatchesExecutePost

> SecureBatchesExecutePost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureBatchExecuteRequest(secureBatchExecuteRequest).Execute()

This API execute on-demand batch transaction.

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
	secureBatchExecuteRequest := *openapiclient.NewSecureBatchExecuteRequest("BatchId_example") // SecureBatchExecuteRequest | Payment Batch Execution Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurePaymentBatchingAPI.SecureBatchesExecutePost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureBatchExecuteRequest(secureBatchExecuteRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentBatchingAPI.SecureBatchesExecutePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureBatchesExecutePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureBatchExecuteRequest** | [**SecureBatchExecuteRequest**](SecureBatchExecuteRequest.md) | Payment Batch Execution Request | 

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


## SecureBatchesPost

> PaymentBatchResponse SecureBatchesPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).StartRow(startRow).PageSize(pageSize).SortField(sortField).Asc(asc).Execute()

This API is used for getting Secure Payment Batches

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
	startRow := float32(8.14) // float32 | Set StartRow (optional)
	pageSize := float32(8.14) // float32 | Set PageSize (optional)
	sortField := "sortField_example" // string | Set SortField (optional)
	asc := true // bool | Set Asc (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentBatchingAPI.SecureBatchesPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).StartRow(startRow).PageSize(pageSize).SortField(sortField).Asc(asc).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentBatchingAPI.SecureBatchesPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureBatchesPost`: PaymentBatchResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentBatchingAPI.SecureBatchesPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureBatchesPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **startRow** | **float32** | Set StartRow | 
 **pageSize** | **float32** | Set PageSize | 
 **sortField** | **string** | Set SortField | 
 **asc** | **bool** | Set Asc | 

### Return type

[**PaymentBatchResponse**](PaymentBatchResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureBatchesTimelinesPost

> []PaymentBatchEventLogResponse SecureBatchesTimelinesPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecurePaymentBatchDetailsRequest(securePaymentBatchDetailsRequest).Execute()

This API will returns batch timeline.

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
	securePaymentBatchDetailsRequest := *openapiclient.NewSecurePaymentBatchDetailsRequest("BatchId_example") // SecurePaymentBatchDetailsRequest | Payment Batch Timeline Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentBatchingAPI.SecureBatchesTimelinesPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecurePaymentBatchDetailsRequest(securePaymentBatchDetailsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentBatchingAPI.SecureBatchesTimelinesPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureBatchesTimelinesPost`: []PaymentBatchEventLogResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentBatchingAPI.SecureBatchesTimelinesPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureBatchesTimelinesPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **securePaymentBatchDetailsRequest** | [**SecurePaymentBatchDetailsRequest**](SecurePaymentBatchDetailsRequest.md) | Payment Batch Timeline Request | 

### Return type

[**[]PaymentBatchEventLogResponse**](PaymentBatchEventLogResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureBatchesTransactionsCancelPost

> SecureBatchesTransactionsCancelPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentBatchCancellationRequest(paymentBatchCancellationRequest).Execute()

This API cancels transactions from an active batch.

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
	paymentBatchCancellationRequest := *openapiclient.NewPaymentBatchCancellationRequest("MerchantId_example", "BatchId_example", "VoidReason_example", []string{"TransactionIds_example"}) // PaymentBatchCancellationRequest | Payment Batch Cancellation Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurePaymentBatchingAPI.SecureBatchesTransactionsCancelPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentBatchCancellationRequest(paymentBatchCancellationRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentBatchingAPI.SecureBatchesTransactionsCancelPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureBatchesTransactionsCancelPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **paymentBatchCancellationRequest** | [**PaymentBatchCancellationRequest**](PaymentBatchCancellationRequest.md) | Payment Batch Cancellation Request | 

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

